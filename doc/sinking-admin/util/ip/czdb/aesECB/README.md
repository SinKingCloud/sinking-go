# aesECB CZDB 既有格式兼容

[文档库](../../../../../README.md) · [Sinking-Admin](../../../../README.md) · [工具包索引](../../../README.md) · [源码](../../../../../../sinking-admin/server/app/util/ip/czdb/aesECB)

从 `server/app/util/ip/czdb/aesECB` 导入。

[本包](../../../../../../sinking-admin/server/app/util/ip/czdb/aesECB/aesECB.go) 为 [CZDB 数据块](../../../../../../sinking-admin/server/app/util/ip/czdb/entity/DecryptedBlock.go) 提供现有文件格式所需的分组处理。正常查询 IP 用 [ip.Query](../../README.md)，不需要在业务层处理这些字节。以下示例只演示本包对自有测试数据的往返读写，不用于新的业务数据存储。

## 接口选择

| 层次 | 接口 | 输入输出和错误 |
| --- | --- | --- |
| 字节 | `AesEncrypt`、`AesDecrypt` | 数据和密钥均为 `[]byte`，返回 `([]byte, error)`。已包含填充处理 |
| 字符串 | `EncryptByAes`、`DecryptByAes` | 密文以标准 Base64 字符串表示，密钥字符串直接转字节。失败可能 panic |
| 分组 | `NewECBEncrypter`、`NewECBDecrypter` | 传 `cipher.Block`，返回 `cipher.BlockMode`。需要整块输入和足够大的目标切片 |
| 填充 | `PKCS5Padding`、`PKCS5UnPadding` | 仅处理字节。不要对上面两个高层接口重复填充或去填充 |

## 用临时数据验证往返

```go
package example

import (
	"bytes"
	"crypto/rand"

	"server/app/util/ip/czdb/aesECB"
)

func RoundTrip() (bool, error) {
	key := make([]byte, 32)
	if _, err := rand.Read(key); err != nil {
		return false, err
	}
	input := []byte("format example")
	encoded, err := aesECB.AesEncrypt(input, key)
	if err != nil {
		return false, err
	}
	decoded, err := aesECB.AesDecrypt(encoded, key)
	if err != nil {
		return false, err
	}
	return bytes.Equal(input, decoded), nil
}
```

字节接口将密钥交给 `aes.NewCipher`，使用 16、24 或 32 字节的原始值。[entity](../entity/README.md) 对授权字符串的 Base64 处理发生在调用本包之前，因此本包接收解码后的原始字节。

本包只处理受控的格式数据。底层块读写和去填充对输入有前置要求，不能把 `error` 返回值当作任意文件的完整校验。不要将这些方法直接作为外部请求接口。
