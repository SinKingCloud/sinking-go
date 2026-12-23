package storage

import (
	"context"
	"crypto/rand"
	"errors"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

// localStorage 每次操作通过 os.Root 访问通道目录，不在客户端缓存文件句柄。
type localStorage struct {
	root   string
	prefix string
}

func newLocalStorage(config Config) (*localStorage, error) {
	if strings.TrimSpace(config.Root) == "" || strings.TrimSpace(config.AccessKeySecret) == "" {
		return nil, errors.New("本地存储配置不完整")
	}
	if !validLocalPath(config.Prefix) {
		return nil, errors.New("本地存储目录不合法")
	}
	return &localStorage{root: config.Root, prefix: config.Prefix}, nil
}

// validLocalPath 保留点开头的目录给临时文件和分片使用。
func validLocalPath(name string) bool {
	if !fs.ValidPath(name) || strings.HasPrefix(name, ".") || strings.Contains(name, "/.") {
		return false
	}
	if strings.ContainsAny(name, "\\:") || strings.IndexFunc(name, func(r rune) bool { return r < 32 }) >= 0 {
		return false
	}
	_, err := filepath.Localize(name)
	return err == nil
}

func (s *localStorage) provider() Provider {
	return ProviderLocal
}

func (s *localStorage) capabilities() capabilities {
	return capabilities{
		smallUpload:       true,
		largeUpload:       true,
		resumeUpload:      true,
		uploadStatusQuery: true,
		copyObject:        true,
		batchDelete:       true,
		protocols:         []uploadProtocol{uploadProtocolMultipart},
		chunkPolicy:       chunkPolicy{defaultSize: defaultChunkSize, minSize: 1},
	}
}

func (s *localStorage) openRoot() (*os.Root, error) {
	base, err := os.OpenRoot(s.root)
	if errors.Is(err, fs.ErrNotExist) {
		if err = os.MkdirAll(s.root, 0750); err != nil {
			return nil, err
		}
		base, err = os.OpenRoot(s.root)
	}
	if err != nil {
		return nil, err
	}
	defer base.Close()
	root, err := base.OpenRoot(s.prefix)
	if errors.Is(err, fs.ErrNotExist) {
		if err = base.MkdirAll(s.prefix, 0750); err != nil {
			return nil, err
		}
		return base.OpenRoot(s.prefix)
	}
	return root, err
}

// Open 打开本地文件，调用方负责关闭。
func (c *Client) Open(key string) (*os.File, error) {
	store, ok := c.storage.(interface {
		open(string) (*os.File, error)
	})
	if !ok {
		return nil, errors.New("当前存储不支持直接打开文件")
	}
	return store.open(key)
}

func (s *localStorage) open(key string) (*os.File, error) {
	if !validLocalPath(key) {
		return nil, errInvalidObjectKey
	}
	root, err := s.openRoot()
	if err != nil {
		return nil, err
	}
	defer root.Close()
	info, err := root.Lstat(key)
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() {
		return nil, errInvalidObjectKey
	}
	return root.Open(key)
}

// writeFile 在目标目录写完临时文件再重命名，避免预览和续传读到半个文件。
func (s *localStorage) writeFile(root *os.Root, key string, write func(*os.File) error) error {
	temp := path.Join(path.Dir(key), ".tmp-"+rand.Text())
	file, err := root.OpenFile(temp, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return err
	}
	err = write(file)
	if closeErr := file.Close(); err == nil {
		err = closeErr
	}
	if err == nil {
		err = root.Rename(temp, key)
	}
	if err != nil {
		_ = root.Remove(temp)
	}
	return err
}

func (s *localStorage) upload(ctx context.Context, request uploadRequest) (*ObjectInfo, error) {
	if !validLocalPath(request.key) {
		return nil, errInvalidObjectKey
	}
	root, err := s.openRoot()
	if err != nil {
		return nil, err
	}
	defer root.Close()
	if err = root.MkdirAll(path.Dir(request.key), 0750); err != nil {
		return nil, err
	}
	err = s.writeFile(root, request.key, func(file *os.File) error {
		if _, err := io.Copy(file, request.body); err != nil {
			return err
		}
		return checkContext(ctx)
	})
	if err != nil {
		return nil, err
	}
	return s.objectInfo(root, request.key)
}

func (s *localStorage) objectInfo(root *os.Root, key string) (*ObjectInfo, error) {
	info, err := root.Lstat(key)
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() {
		return nil, errInvalidObjectKey
	}
	return &ObjectInfo{Key: key, ProviderKey: path.Join(s.prefix, key), Size: info.Size(),
		LastModified: info.ModTime(), ContentType: detectContentType("", key)}, nil
}

func (s *localStorage) stat(ctx context.Context, key string) (*ObjectInfo, error) {
	if !validLocalPath(key) {
		return nil, errInvalidObjectKey
	}
	root, err := s.openRoot()
	if err != nil {
		return nil, err
	}
	defer root.Close()
	return s.objectInfo(root, key)
}

func (s *localStorage) exists(ctx context.Context, key string) (bool, error) {
	_, err := s.stat(ctx, key)
	if errors.Is(err, fs.ErrNotExist) {
		return false, nil
	}
	return err == nil, err
}

func (s *localStorage) delete(ctx context.Context, key string) error {
	return s.deleteMany(ctx, []string{key})
}

func (s *localStorage) deleteMany(ctx context.Context, keys []string) error {
	root, err := s.openRoot()
	if err != nil {
		return err
	}
	defer root.Close()
	for _, key := range keys {
		if err = checkContext(ctx); err != nil {
			return err
		}
		if !validLocalPath(key) {
			return errInvalidObjectKey
		}
		if err = root.Remove(key); err != nil && !errors.Is(err, fs.ErrNotExist) {
			return err
		}
	}
	return nil
}

func (s *localStorage) list(ctx context.Context, request ListRequest) (*ListResult, error) {
	root, err := s.openRoot()
	if err != nil {
		return nil, err
	}
	defer root.Close()
	if request.Limit <= 0 {
		request.Limit = 100
	}
	var keys []string
	err = fs.WalkDir(root.FS(), ".", func(key string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if err = checkContext(ctx); err != nil {
			return err
		}
		if entry.IsDir() {
			if key == "." {
				return nil
			}
			if strings.HasPrefix(entry.Name(), ".") {
				return fs.SkipDir
			}
			if strings.HasPrefix(request.Prefix, key+"/") || strings.HasPrefix(key+"/", request.Prefix) {
				return nil
			}
			return fs.SkipDir
		}
		if !entry.Type().IsRegular() || !validLocalPath(key) || !strings.HasPrefix(key, request.Prefix) || key <= request.Marker {
			return nil
		}
		keys = append(keys, key)
		return nil
	})
	if err != nil {
		return nil, err
	}
	// 目录遍历顺序和对象名的字典序不同，分页标记按完整对象名比较。
	slices.Sort(keys)
	result := &ListResult{Objects: []ObjectInfo{}, HasMore: len(keys) > request.Limit}
	if result.HasMore {
		keys = keys[:request.Limit]
		result.NextMarker = keys[len(keys)-1]
	}
	for _, key := range keys {
		info, err := s.objectInfo(root, key)
		if err != nil {
			return nil, err
		}
		result.Objects = append(result.Objects, *info)
	}
	return result, nil
}

func (s *localStorage) copy(ctx context.Context, sourceKey, destinationKey string) (*CopyResult, error) {
	if sourceKey == destinationKey {
		return nil, errInvalidObjectKey
	}
	file, err := s.open(sourceKey)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	info, err := s.upload(ctx, uploadRequest{key: destinationKey, body: file})
	if err != nil {
		return nil, err
	}
	return &CopyResult{SourceKey: sourceKey, DestinationKey: destinationKey, CopiedAt: info.LastModified}, nil
}

// preview 打开文件流，保留修改时间供 HTTP 范围请求和条件请求使用。
func (s *localStorage) preview(key string) (*Preview, error) {
	file, err := s.open(key)
	if err != nil {
		return nil, err
	}
	info, err := file.Stat()
	if err != nil {
		file.Close()
		return nil, err
	}
	return &Preview{Name: info.Name(), File: file, LastModified: info.ModTime()}, nil
}

// 本地对象通过业务预览接口读取，不公开服务器目录。
func (s *localStorage) publicURL(key string) (string, error) {
	return "", errors.New("本地文件不提供公开地址")
}

func (s *localStorage) signedURL(ctx context.Context, key string, expire time.Duration) (string, error) {
	return "", errSignedURLNotSupported
}
