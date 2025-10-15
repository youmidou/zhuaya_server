package ymd_credential

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"time"
)

// CredentialInfo 登录凭证信息结构定义
type CredentialInfo struct {
	UserId         string    `json:"userId"`         // 用户唯一标识
	ExpiresAt      time.Time `json:"expires_at"`     // 凭证过期时间
	DeviceId       string    `json:"deviceId"`       // 设备唯一标识
	FacebookId     string    `json:"facebookId"`     // Facebook第三方登录ID
	AppleId        string    `json:"appleId"`        // Apple第三方登录ID
	HmsId          string    `json:"hmsId"`          // 华为账号登录ID
	ValidityPeriod string    `json:"validityPeriod"` // 有效期描述(如"24h","7d")
}

// GenerateLoginCredential 登录凭证管理器实现
type GenerateLoginCredential struct {
	secretKey []byte // 用于Token签名的密钥
}

// NewGenerateLoginCredential("ymd") 创建登录凭证管理器实例
func NewGenerateLoginCredential(secretKey string) *GenerateLoginCredential {
	return &GenerateLoginCredential{
		secretKey: []byte(secretKey),
	}
}

// GenerateLoginCredential 生成登录凭证并返回对应的Token
func (t *GenerateLoginCredential) GenerateLoginCredential(
	userId, deviceId, facebookId, appleId, hmsId, validityPeriod string,
) (string, *CredentialInfo, error) {
	// 验证必要参数
	if userId == "" {
		return "", nil, errors.New("userId cannot be empty")
	}
	if deviceId == "" {
		return "", nil, errors.New("deviceId cannot be empty")
	}

	// 设置默认有效期
	if validityPeriod == "" {
		validityPeriod = "7d"
	}

	// 解析有效期并计算过期时间
	expiresAt, err := parseValidityPeriod(validityPeriod)
	if err != nil {
		return "", nil, err
	}

	// 构建凭证信息
	credential := &CredentialInfo{
		UserId:         userId,
		ExpiresAt:      expiresAt,
		DeviceId:       deviceId,
		FacebookId:     facebookId,
		AppleId:        appleId,
		HmsId:          hmsId,
		ValidityPeriod: validityPeriod,
	}

	// 生成Token
	token, err := t.SetCredentialInfo(credential)
	if err != nil {
		return "", nil, err
	}

	return token, credential, nil
}

// SetCredentialInfo 将CredentialInfo转换为加密的Token
func (t *GenerateLoginCredential) SetCredentialInfo(credential *CredentialInfo) (string, error) {
	// 序列化CredentialInfo为JSON
	data, err := json.Marshal(credential)
	if err != nil {
		return "", errors.New("failed to marshal credential: " + err.Error())
	}

	// Base64编码
	tokenPart := base64.URLEncoding.EncodeToString(data)

	// 生成签名
	signature := t.generateSignature(tokenPart)

	// 组合Token和签名
	return tokenPart + "." + signature, nil
}

// GetCredentialInfo 从Token解析出CredentialInfo
func (t *GenerateLoginCredential) GetCredentialInfo(token string) (*CredentialInfo, error) {
	// 分割Token和签名
	parts := splitTokenAndSignature(token)
	if len(parts) != 2 {
		return nil, errors.New("invalid token format")
	}

	tokenPart := parts[0]
	signaturePart := parts[1]

	// 验证签名
	if !t.verifySignature(tokenPart, signaturePart) {
		return nil, errors.New("invalid token signature")
	}

	// Base64解码
	decoded, err := base64.URLEncoding.DecodeString(tokenPart)
	if err != nil {
		return nil, errors.New("failed to decode token: " + err.Error())
	}

	// 反序列化为CredentialInfo
	var info CredentialInfo
	if err := json.Unmarshal(decoded, &info); err != nil {
		return nil, errors.New("failed to unmarshal token: " + err.Error())
	}

	// 检查是否过期
	if time.Now().After(info.ExpiresAt) {
		return nil, errors.New("token has expired")
	}

	return &info, nil
}

// 生成HMAC签名
func (t *GenerateLoginCredential) generateSignature(data string) string {
	h := hmac.New(sha256.New, t.secretKey)
	h.Write([]byte(data))
	return base64.URLEncoding.EncodeToString(h.Sum(nil))
}

// 验证签名
func (t *GenerateLoginCredential) verifySignature(data, signature string) bool {
	generated := t.generateSignature(data)
	return hmac.Equal([]byte(generated), []byte(signature))
}

// 分割Token和签名部分
func splitTokenAndSignature(token string) []string {
	for i := len(token) - 1; i >= 0; i-- {
		if token[i] == '.' {
			return []string{token[:i], token[i+1:]}
		}
	}
	return []string{token}
}

// 解析有效期字符串为时间
func parseValidityPeriod(validityPeriod string) (time.Time, error) {
	if len(validityPeriod) < 1 {
		return time.Time{}, errors.New("invalid validity period")
	}

	// 提取数值和单位
	unit := validityPeriod[len(validityPeriod)-1:]
	valueStr := validityPeriod[:len(validityPeriod)-1]

	// 解析为时间间隔
	duration, err := time.ParseDuration(valueStr + unit)
	if err != nil {
		return time.Time{}, errors.New("invalid validity period format, use '1h', '24h', '7d' etc.")
	}

	// 计算过期时间
	return time.Now().Add(duration), nil
}
