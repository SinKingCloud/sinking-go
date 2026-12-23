# captcha 滑动验证码

[文档库](../../../README.md) · [Sinking-Admin](../../README.md) · [工具包索引](../README.md) · [源码](../../../../sinking-admin/server/app/util/captcha)

从 `server/app/util/captcha` 导入。本包生成滑块图片和答案，并校验坐标。验证码标识、缓存和过期由业务层处理。项目接入见 [验证服务的 GetCaptcha 和 CheckCaptcha](../../../../sinking-admin/server/app/service/verify/captcha.go)。

## 滑块验证码的生成和校验

`GenSlide()` 依次返回 `*slide.Block`、主图 Base64、副图 Base64、主图高度、主图宽度和 `error`。尺寸顺序是**先高后宽**，单位为像素。`Block.DX/DY` 是前端显示滑块的初始位置，`Block.X/Y` 是校验目标，不能把完整的 `Block` 下发给客户端。

[验证码接口](../../../../sinking-admin/server/app/http/controller/auth/captcha.go) 要求请求参数 `token` 长度为 16，并通过响应中的 `data.key` 返回该标识。[登录接口](../../../../sinking-admin/server/app/http/controller/auth/login.go) 要求同时提交账号信息、同一个 `token` 和最终坐标 `captcha_x`、`captcha_y`。

本例用 `id` 表示验证码标识。生成时用 [缓存接口](../cache/README.md) `store` 保存答案，校验时先按验证码标识加锁，读取并删除答案后再比对坐标。两步复用[验证服务](../../../../sinking-admin/server/app/service/verify/verify.go)注入的 `cache.Interface`。

```go
package example

import (
	"encoding/json"
	"errors"

	"server/app/constant"
	"server/app/util/cache"
	"server/app/util/captcha"

	"github.com/wenlng/go-captcha/v2/slide"
)

func CreateSlide(store cache.Interface, id string) (map[string]any, error) {
	block, master, tile, height, width, err := captcha.GenSlide()
	if err != nil {
		return nil, err
	}
	raw, err := json.Marshal(block)
	if err != nil {
		return nil, err
	}
	if !store.SetWithExpire(constant.CacheNameWithCaptcha+id, string(raw), constant.CacheTimeWithCaptcha) {
		return nil, errors.New("保存滑块答案失败")
	}
	return map[string]any{
		"key": id, "image_base64": master, "tile_base64": tile,
		"height": height, "width": width,
		"tile_height": block.Height, "tile_width": block.Width,
		"tile_x": block.DX, "tile_y": block.DY,
	}, nil
}

func CheckSlideAnswer(store cache.Interface, id string, x, y int) bool {
	cacheKey := constant.CacheNameWithCaptcha + id
	lockKey := constant.LockVerify + cacheKey
	if !store.Lock(lockKey, constant.LockTimeVerify) {
		return false
	}
	defer store.UnLock(lockKey)
	raw, exists := store.Get(cacheKey)
	if !exists || !store.Delete(cacheKey) {
		return false
	}
	var block *slide.Block
	if err := json.Unmarshal([]byte(raw), &block); err != nil {
		return false
	}
	return captcha.CheckSlide(x, y, block)
}
```

- `CheckSlide(x, y, block)` 要求横、纵坐标与目标的偏差各不超过 4 像素。`block == nil` 时返回 `false`。请提交滑块在原图中的最终坐标，缩放显示后须换算回原图像素。
- [缓存常量](../../../../sinking-admin/server/app/constant/cache.go) 使用 `Captcha_` 前缀，有效期 600000 毫秒（10 分钟）。写入失败时不返回图片。答案在比对坐标前删除，即使答错也要重新获取验证码。获取锁失败、键过期、读取或删除失败时，校验返回 `false`。
- 导入包时自动加载滑块资源。若加载背景或图块失败，初始化会提前返回，生成器可能未就绪。正常生成过程中的失败通过 `GenSlide` 的 `error` 返回，勿缓存失败结果。

源码见 [slider.go](../../../../sinking-admin/server/app/util/captcha/slider.go)。
