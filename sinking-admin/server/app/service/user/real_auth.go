package user

import (
	"encoding/json"
	"errors"
	"server/app/constant"
	"server/app/enum/real_auth_status"
	"server/app/enum/real_auth_type"
	repositoryUser "server/app/repository/user"
	repositoryUserRealAuth "server/app/repository/user_real_auth"
	"server/app/util/aliyun"
	"server/app/util/str"
	"strconv"
	"strings"
	"time"

	"gorm.io/gorm"
)

// GetRealAuthInfo 获取实名信息。
func (s *service) GetRealAuthInfo(userId int64, refresh bool) (*RealAuthInfo, error) {
	if userId <= 0 {
		return nil, errors.New("用户ID不能为空")
	}
	cacheKey := constant.CacheNameWithRealAuthInfo + strconv.FormatInt(userId, 10)
	if !refresh {
		if data, exists := s.cache.Get(cacheKey); exists && data != "" {
			var cacheInfo RealAuthInfo
			if err := json.Unmarshal([]byte(data), &cacheInfo); err == nil {
				return &cacheInfo, nil
			}
			s.cache.Delete(cacheKey)
		}
	}
	userInfo, err := s.GetInfo(userId, false)
	if err != nil {
		return nil, errors.Join(errors.New("获取用户信息失败"), err)
	}
	info := &RealAuthInfo{
		UserId: userId,
		Type:   userInfo.RealAuthType,
		Status: userInfo.RealAuthStatus,
	}
	authInfo, err := s.repositoryUserRealAuth.FindOrCreateByUserId(userId)
	if err != nil {
		return nil, errors.Join(errors.New("获取实名信息失败"), err)
	}
	if authInfo == nil || authInfo.Id <= 0 {
		return nil, errors.New("获取实名信息失败,实名信息不存在")
	}
	info.Type = authInfo.Type
	info.Status = authInfo.Status
	info.CompanyName = authInfo.CompanyName
	info.CompanyNo = authInfo.CompanyNo
	info.CardName = authInfo.CardName
	info.CardNo = authInfo.CardNo
	info.AuthTime = authInfo.AuthTime
	if strings.TrimSpace(authInfo.Files) != "" {
		var files RealAuthFiles
		if err := json.Unmarshal([]byte(authInfo.Files), &files); err == nil {
			info.Files = &files
			if s.configService == nil {
				return nil, errors.New("配置服务未初始化")
			}
			aliConfig := s.configService.GetSysConfigs(constant.AliGroup, false)
			domain := strings.TrimRight(strings.TrimSpace(aliConfig[constant.AliFaceDomain]), "/")
			if domain != "" {
				if !strings.HasPrefix(domain, "http://") && !strings.HasPrefix(domain, "https://") {
					domain = "https://" + domain
				}
				if info.Files.VideoPath != "" && !strings.HasPrefix(info.Files.VideoPath, "http://") && !strings.HasPrefix(info.Files.VideoPath, "https://") {
					info.Files.VideoPath = domain + "/" + strings.TrimLeft(info.Files.VideoPath, "/")
				}
				for i, path := range info.Files.PicPaths {
					if path == "" || strings.HasPrefix(path, "http://") || strings.HasPrefix(path, "https://") {
						continue
					}
					info.Files.PicPaths[i] = domain + "/" + strings.TrimLeft(path, "/")
				}
			}
		}
	}
	if data, err := json.Marshal(info); err == nil {
		s.cache.SetWithExpire(cacheKey, string(data), constant.CacheTimeWithRealAuthInfo)
	}
	return info, nil
}

// InitRealAuth 发起实名认证。
func (s *service) InitRealAuth(userId int64, authType int, cardName, cardNo, companyName, companyNo, env string) (string, string, error) {
	if userId <= 0 {
		return "", "", errors.New("用户ID不能为空")
	}
	if _, ok := real_auth_type.Map()[authType]; !ok || authType == real_auth_type.UnAuth {
		return "", "", errors.New("实名类型不合法")
	}
	if cardName == "" {
		return "", "", errors.New("身份证姓名不能为空")
	}
	if cardNo == "" {
		return "", "", errors.New("身份证号码不能为空")
	}
	if env == "" {
		return "", "", errors.New("环境信息不能为空")
	}
	if authType == real_auth_type.Company {
		if companyName == "" {
			return "", "", errors.New("企业名称不能为空")
		}
		if companyNo == "" {
			return "", "", errors.New("企业编码不能为空")
		}
	}
	if s.configService == nil {
		return "", "", errors.New("配置服务未初始化")
	}
	lockKey := constant.LockRealAuth + strconv.FormatInt(userId, 10)
	unlock, ok := s.cache.Lock(lockKey, constant.LockTimeRealAuth)
	if !ok {
		return "", "", errors.New("系统繁忙,请稍候重试")
	}
	defer unlock()
	authInfo, err := s.repositoryUserRealAuth.FindOrCreateByUserId(userId)
	if err != nil {
		return "", "", errors.Join(errors.New("获取实名信息失败"), err)
	}
	if authInfo != nil && authInfo.Status == real_auth_status.Authed {
		return "", "", errors.New("账户已实名成功")
	}
	aliConfig := s.configService.GetSysConfigs(constant.AliGroup, false)
	key := strings.TrimSpace(aliConfig[constant.AliKey])
	secret := strings.TrimSpace(aliConfig[constant.AliSecret])
	if key == "" || secret == "" {
		return "", "", errors.New("阿里云配置不完整")
	}
	ali, err := aliyun.New(key, secret)
	if err != nil {
		return "", "", err
	}
	if authType == real_auth_type.Company {
		if err = ali.Company.Verify(companyName, companyNo, cardName, cardNo); err != nil {
			return "", "", err
		}
	}
	scene := strings.TrimSpace(aliConfig[constant.AliFaceScene])
	if scene == "" {
		return "", "", errors.New("实名认证场景ID未配置")
	}
	sceneId, err := strconv.ParseInt(scene, 10, 64)
	if err != nil || sceneId <= 0 {
		return "", "", errors.New("实名认证场景ID配置不合法")
	}
	webConfig := s.configService.GetSysConfigs(constant.WebGroup, false)
	returnUrl := strings.TrimRight(strings.TrimSpace(webConfig[constant.WebUrl]), "/")
	callbackUrl := strings.TrimPrefix(strings.TrimRight(strings.TrimSpace(webConfig[constant.WebApi]), "/"), "http://")
	if !strings.HasPrefix(callbackUrl, "https://") && !strings.HasPrefix(callbackUrl, "http://") {
		callbackUrl = "https://" + callbackUrl
	} else {
		callbackUrl = strings.Replace(callbackUrl, "http://", "https://", 1)
	}
	callbackUrl += "/callback/certificate"
	id, err := str.GetSnowWorkIns().TryGetId()
	if err != nil {
		return "", "", err
	}
	outerOrderNo := strconv.FormatInt(id, 10)
	result, err := ali.Face.Init(sceneId, outerOrderNo, cardNo, cardName, returnUrl, callbackUrl, env)
	if err != nil {
		return "", "", err
	}
	process := &realAuthProcess{
		UserId:       userId,
		Type:         authType,
		CompanyName:  companyName,
		CompanyNo:    companyNo,
		CardName:     cardName,
		CardNo:       cardNo,
		CertifyId:    result.CertifyId,
		CertifyUrl:   result.CertifyUrl,
		SceneId:      sceneId,
		AccessKey:    key,
		AccessSecret: secret,
		OuterOrderNo: outerOrderNo,
	}
	processData, err := json.Marshal(process)
	if err != nil {
		return "", "", errors.Join(errors.New("生成实名流程缓存失败"), err)
	}
	if !s.cache.SetWithExpire(constant.CacheNameWithRealAuthProcess+process.CertifyId, string(processData), constant.CacheTimeWithRealAuthProcess) {
		return "", "", errors.New("写入实名流程缓存失败")
	}
	return result.CertifyId, result.CertifyUrl, nil
}

// VerifyRealAuth 查询实名认证状态，认证通过后写入实名记录。
func (s *service) VerifyRealAuth(certifyId string) (*RealAuthInfo, *aliyun.FaceQueryResult, error) {
	certifyId = strings.TrimSpace(certifyId)
	if certifyId == "" {
		return nil, nil, errors.New("认证ID不能为空")
	}
	cacheKey := constant.CacheNameWithRealAuthProcess + certifyId
	data, exists := s.cache.Get(cacheKey)
	if !exists || data == "" {
		return nil, nil, errors.New("未查询到实名认证流程,请重新发起认证")
	}
	var process realAuthProcess
	if err := json.Unmarshal([]byte(data), &process); err != nil {
		s.cache.Delete(cacheKey)
		return nil, nil, errors.New("未查询到实名认证流程,请重新发起认证")
	}
	if process.UserId <= 0 || process.SceneId <= 0 || process.AccessKey == "" || process.AccessSecret == "" {
		s.cache.Delete(cacheKey)
		return nil, nil, errors.New("未查询到实名认证流程,请重新发起认证")
	}
	userId := process.UserId
	lockKey := constant.LockRealAuth + strconv.FormatInt(userId, 10)
	unlock, ok := s.cache.Lock(lockKey, constant.LockTimeRealAuth)
	if !ok {
		return nil, nil, errors.New("系统繁忙,请稍候重试")
	}
	defer unlock()

	userInfo, err := s.GetInfo(userId, false)
	if err != nil {
		return nil, nil, errors.Join(errors.New("获取用户信息失败"), err)
	}
	authInfo, err := s.repositoryUserRealAuth.FindOrCreateByUserId(userId)
	if err != nil {
		return nil, nil, errors.Join(errors.New("获取实名信息失败"), err)
	}
	if authInfo != nil && authInfo.Status == real_auth_status.Authed {
		if userInfo.RealAuthStatus != real_auth_status.Authed {
			status := real_auth_status.Authed
			if err = s.repositoryUser.UpdateById(userId, &repositoryUser.UpdateUser{
				RealAuthType:   &authInfo.Type,
				RealAuthStatus: &status,
			}); err != nil {
				return nil, nil, errors.Join(errors.New("更新用户实名状态失败"), err)
			}
		}
		s.cache.Delete(
			constant.CacheNameWithUserInfo+strconv.FormatInt(userId, 10),
			constant.CacheNameWithRealAuthInfo+strconv.FormatInt(userId, 10),
			cacheKey,
		)
		info, err := s.GetRealAuthInfo(userId, true)
		return info, nil, err
	}
	ali, err := aliyun.New(process.AccessKey, process.AccessSecret)
	if err != nil {
		return nil, nil, err
	}
	result, err := ali.Face.Query(process.CertifyId, process.SceneId)
	if err != nil {
		return nil, result, err
	}
	if result == nil || !result.Passed {
		return nil, result, errors.New("实名认证未通过")
	}
	files := &RealAuthFiles{
		Bucket:    result.Bucket,
		PicPaths:  result.PicPaths,
		VideoPath: result.VideoPath,
	}
	filesData, err := json.Marshal(files)
	if err != nil {
		return nil, result, errors.Join(errors.New("生成实名资料失败"), err)
	}
	err = s.database.Transaction(func(tx *gorm.DB) error {
		authInfo, err = s.repositoryUserRealAuth.FindOrCreateByUserId(userId, tx)
		if err != nil {
			return errors.Join(errors.New("获取实名信息失败"), err)
		}
		if authInfo == nil || authInfo.Id <= 0 {
			return errors.New("获取实名信息失败")
		}
		if authInfo.Status == real_auth_status.Authed {
			return nil
		}
		filesValue := string(filesData)
		status := real_auth_status.Authed
		authTime := str.DateTime(time.Now())
		if err = s.repositoryUserRealAuth.UpdateById(authInfo.Id, &repositoryUserRealAuth.UpdateRealAuth{
			Type:        &process.Type,
			CompanyName: &process.CompanyName,
			CompanyNo:   &process.CompanyNo,
			CardName:    &process.CardName,
			CardNo:      &process.CardNo,
			Files:       &filesValue,
			Status:      &status,
			AuthTime:    &authTime,
		}, tx); err != nil {
			return errors.Join(errors.New("更新实名记录失败"), err)
		}
		if err = s.repositoryUser.UpdateById(userId, &repositoryUser.UpdateUser{
			RealAuthType:   &process.Type,
			RealAuthStatus: &status,
		}, tx); err != nil {
			return errors.Join(errors.New("更新用户实名状态失败"), err)
		}
		return nil
	})
	if err != nil {
		return nil, result, err
	}
	s.cache.Delete(
		constant.CacheNameWithUserInfo+strconv.FormatInt(userId, 10),
		constant.CacheNameWithRealAuthInfo+strconv.FormatInt(userId, 10),
		cacheKey,
	)
	info, err := s.GetRealAuthInfo(userId, true)
	return info, result, err
}
