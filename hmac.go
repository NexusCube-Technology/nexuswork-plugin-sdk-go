package sdk

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"
)

const (
	HeaderSignature = "X-NexusWork-Signature"
	HeaderTimestamp = "X-NexusWork-Timestamp"
	HeaderPluginKey = "X-NexusWork-Plugin-Key"

	// DefaultSignatureWindow 默认允许的防重放时间漂移窗口
	DefaultSignatureWindow = 5 * time.Minute
)

var (
	ErrMissingSignature = errors.New("缺少宿主签名头 X-NexusWork-Signature")
	ErrInvalidTimestamp = errors.New("签名时间戳非法或已超出允许漂移窗口")
	ErrSignatureMismatch = errors.New("宿主 HMAC-SHA256 签名核验不通过")
)

// SignRequest 按 NexusWork 协议计算 HMAC-SHA256 签名：sha256=hex(HMAC(secret, timestamp+"."+body))
func SignRequest(secret, timestamp string, body []byte) string {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(timestamp + "."))
	mac.Write(body)
	return "sha256=" + hex.EncodeToString(mac.Sum(nil))
}

// VerifyRequestSignature 校验来自 NexusWork 宿主的双向 HMAC-SHA256 请求签名与防重放时间戳
func VerifyRequestSignature(secret string, headers http.Header, body []byte, now time.Time, maxSkew time.Duration) error {
	sec := strings.TrimSpace(secret)
	if sec == "" {
		return nil
	}
	sig := strings.TrimSpace(headers.Get(HeaderSignature))
	if sig == "" {
		return ErrMissingSignature
	}
	ts := strings.TrimSpace(headers.Get(HeaderTimestamp))
	if ts != "" {
		unixSec, err := strconv.ParseInt(ts, 10, 64)
		if err != nil {
			return ErrInvalidTimestamp
		}
		if maxSkew > 0 {
			diff := now.Sub(time.Unix(unixSec, 0))
			if diff < 0 {
				diff = -diff
			}
			if diff > maxSkew {
				return ErrInvalidTimestamp
			}
		}
		expected := SignRequest(sec, ts, body)
		if hmac.Equal([]byte(sig), []byte(expected)) {
			return nil
		}
	}
	// 兼容不带时间戳的纯 body 签名格式
	mac := hmac.New(sha256.New, []byte(sec))
	mac.Write(body)
	expectedBodyOnly := "sha256=" + hex.EncodeToString(mac.Sum(nil))
	if hmac.Equal([]byte(sig), []byte(expectedBodyOnly)) {
		return nil
	}
	return ErrSignatureMismatch
}

// ComputeSyncHash 对任意可 JSON 序列化的同步载荷计算规范化 SHA-256 指纹，用于幂等同步防回环
func ComputeSyncHash(payload any) string {
	raw, err := json.Marshal(payload)
	if err != nil {
		return ""
	}
	sum := sha256.Sum256(raw)
	return "sha256:" + hex.EncodeToString(sum[:])
}

var sensitivePatterns = []*regexp.Regexp{
	regexp.MustCompile(`(?i)(bearer\s+)[a-z0-9._\-]{12,}`),
	regexp.MustCompile(`(?i)((?:api[_-]?token|password|passwd|secret|access[_-]?key|private[_-]?key)\s*[:=]\s*["']?)([^\s"',;]{6,})`),
	regexp.MustCompile(`AKIA[0-9A-Z]{16}`),
	regexp.MustCompile(`gh[pousr]_[A-Za-z0-9_]{20,}`),
}

// MaskSensitiveText 对准备注入 AI Prompt 或展示卡片的外部文本执行常见密钥/凭据脱敏
func MaskSensitiveText(input string) string {
	out := input
	out = sensitivePatterns[0].ReplaceAllString(out, "${1}[REDACTED]")
	out = sensitivePatterns[1].ReplaceAllString(out, "${1}[REDACTED]")
	out = sensitivePatterns[2].ReplaceAllString(out, "[REDACTED_AWS_KEY]")
	out = sensitivePatterns[3].ReplaceAllString(out, "[REDACTED_GH_TOKEN]")
	return out
}

// TruncateRunes 按字符数安全截断文本（不破坏 UTF-8 多字节字符）
func TruncateRunes(s string, max int) string {
	if max <= 0 {
		return ""
	}
	r := []rune(s)
	if len(r) <= max {
		return s
	}
	return fmt.Sprintf("%s…", string(r[:max]))
}
