# captcha 字符图片与滑动验证码

[文档库](../../../README.md) · [Sinking-Consul](../../README.md) · [工具包索引](../README.md) · [源码](../../../../sinking-consul/server/app/util/captcha)

从 `server/app/util/captcha` 导入。本包生成字符图片和滑块图片，并校验滑块坐标。项目登录使用滑块验证码，接入见 [认证服务的 GetCaptcha 和 CheckCaptcha](../../../../sinking-consul/server/app/service/auth/captcha.go)。

## 生成字符验证码并编码为 PNG

`NewCaptchaRandCode(num int)` 返回 `(*Image, string)`，前者包装了 `github.com/afocus/captcha` 的图像，可直接传给 `png.Encode`，后者是正确答案。`num` 是字符数，当前依赖在非正数时按 4 处理。画布为 256×128 像素，干扰参数为 64。已有验证码字符串时可用 `NewCaptchaCode(code string) *Image` 绘制，空串会被底层库替换为 `unknown`。

```go
package example

import (
	"bytes"
	"image/png"

	"server/app/util/captcha"
)

func CodePNG() (imageBytes []byte, answer string, err error) {
	img, answer := captcha.NewCaptchaRandCode(4)
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		return nil, "", err
	}
	return buf.Bytes(), answer, nil
}
```

将 `answer` 与验证码标识一起在服务端短期保存。客户端只接收标识和图片，图片二进制响应使用 `image/png`。大小写、输入空格等比较规则由业务决定，本包没有字符校验函数。

## 滑块验证码的生成和校验

`GenSlide()` 依次返回 `*slide.Block`、主图 Base64、副图 Base64、主图高度、主图宽度和 `error`。尺寸顺序是**先高后宽**，单位为像素。`Block.DX/DY` 是前端显示滑块的初始位置，`Block.X/Y` 是校验目标，不能把完整的 `Block` 下发给客户端。

[验证码接口](../../../../sinking-consul/server/app/http/controller/auth/captcha.go) 要求请求参数 `token` 长度为 16，并通过响应中的 `data.key` 返回该标识。[登录接口](../../../../sinking-consul/server/app/http/controller/auth/login.go) 要求同时提交账号信息、同一个 `token` 和最终坐标 `captcha_x`、`captcha_y`。

本例用 `id` 表示验证码标识，`store` 是已初始化的 [缓存接口](../cache/README.md)。

```go
package example

import (
	"encoding/json"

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
	store.SetWithExpire(constant.CacheNameWithCaptcha+id, string(raw), constant.CacheTimeWithCaptcha)
	return map[string]any{
		"key": id, "image_base64": master, "tile_base64": tile,
		"height": height, "width": width,
		"tile_height": block.Height, "tile_width": block.Width,
		"tile_x": block.DX, "tile_y": block.DY,
	}, nil
}

func CheckSlideAnswer(store cache.Interface, id string, x, y int) bool {
	key := constant.CacheNameWithCaptcha + id
	raw, ok := store.Get(key).(string)
	if !ok {
		return false
	}
	store.Delete(key)
	var block *slide.Block
	if err := json.Unmarshal([]byte(raw), &block); err != nil {
		return false
	}
	return captcha.CheckSlide(x, y, block)
}
```

- `CheckSlide(x, y, block)` 要求横、纵坐标与目标的偏差各不超过 4 像素。`block == nil` 时返回 `false`。请提交滑块在原图中的最终坐标，缩放显示后须换算回原图像素。
- [缓存常量](../../../../sinking-consul/server/app/constant/cache.go) 使用 `Captcha_` 前缀，有效期为 `10 * time.Minute`。项目先 `Get` 再 `Delete`，即使答错也要重新获取验证码。两步之间可能有并发读取，严格的一次性校验需要缓存支持原子取出并删除。
- 服务启动时调用 `InitSlide()` 加载滑块资源。加载失败时，服务通过 `global.App.Log` 记录错误并退出。独立调用 `GenSlide()` 时会自动完成同一次初始化，失败时返回 `error`。字符验证码在首次调用时通过 `NewTtf()` 加载内置字体，加载失败会 panic。

源码见 [字符生成](../../../../sinking-consul/server/app/util/captcha/captcha.go)、[内置字体](../../../../sinking-consul/server/app/util/captcha/ttf.go)、[滑块生成与校验](../../../../sinking-consul/server/app/util/captcha/slider.go)。
