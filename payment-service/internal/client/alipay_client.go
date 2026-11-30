package client

import (
	"crypto"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/pem"
	"errors"
	"fmt"
	"payment-service/internal/model"

	"github.com/sirupsen/logrus"
)

// AlipayConfig 支付宝配置
type AlipayConfig struct {
	AppID      string
	PrivateKey string
	PublicKey  string
	GatewayURL string
	ReturnURL  string
	NotifyURL  string
}

// alipayClient 支付宝客户端实现
type alipayClient struct {
	config AlipayConfig
	logger *logrus.Logger
}

// NewAlipayClient 创建支付宝客户端实例
func NewAlipayClient(config AlipayConfig, logger *logrus.Logger) AlipayClient {
	return &alipayClient{
		config: config,
		logger: logger,
	}
}

// CreatePayment 创建支付宝支付
func (c *alipayClient) CreatePayment(orderID string, amount float64, subject string, body string) (string, error) {
	// 在实际项目中，这里应该调用支付宝SDK创建支付订单
	// 这里返回一个模拟的支付链接（沙箱环境）
	payURL := fmt.Sprintf("%s?app_id=%s&out_trade_no=%s&total_amount=%f&subject=%s&body=%s&return_url=%s&notify_url=%s&sign=mock_sign",
		c.config.GatewayURL,
		c.config.AppID,
		orderID,
		amount,
		subject,
		body,
		c.config.ReturnURL,
		c.config.NotifyURL,
	)
	
	c.logger.Infof("Created alipay payment for order: %s, amount: %f", orderID, amount)
	return payURL, nil
}

// VerifyNotify 验证支付宝回调通知
func (c *alipayClient) VerifyNotify(notifyReq *model.AlipayNotifyRequest) (bool, error) {
	// 在实际项目中，这里应该使用支付宝SDK验证签名
	// 这里简单验证一下必要字段
	if notifyReq.AppID != c.config.AppID {
		return false, errors.New("invalid app_id")
	}
	
	if notifyReq.OutTradeNo == "" || notifyReq.TradeNo == "" {
		return false, errors.New("missing required fields")
	}
	
	c.logger.Infof("Verified alipay notify for order: %s, trade_no: %s", notifyReq.OutTradeNo, notifyReq.TradeNo)
	return true, nil
}

// VerifyReturn 验证支付宝同步返回
func (c *alipayClient) VerifyReturn(returnReq *model.AlipayReturnRequest) (bool, error) {
	// 在实际项目中，这里应该使用支付宝SDK验证签名
	// 这里简单验证一下必要字段
	if returnReq.AppID != c.config.AppID {
		return false, errors.New("invalid app_id")
	}
	
	if returnReq.OutTradeNo == "" {
		return false, errors.New("missing out_trade_no")
	}
	
	c.logger.Infof("Verified alipay return for order: %s", returnReq.OutTradeNo)
	return true, nil
}

// QueryPayment 查询支付状态
func (c *alipayClient) QueryPayment(orderID string) (string, error) {
	// 在实际项目中，这里应该调用支付宝SDK查询支付状态
	// 这里返回模拟的支付状态
	c.logger.Infof("Query alipay payment status for order: %s", orderID)
	
	// 模拟返回支付成功状态
	return "TRADE_SUCCESS", nil
}

// CancelPayment 取消支付
func (c *alipayClient) CancelPayment(orderID string) (bool, error) {
	// 在实际项目中，这里应该调用支付宝SDK取消支付
	c.logger.Infof("Cancel alipay payment for order: %s", orderID)
	return true, nil
}

// RefundPayment 退款
func (c *alipayClient) RefundPayment(orderID string, refundAmount float64, refundReason string) (bool, error) {
	// 在实际项目中，这里应该调用支付宝SDK退款
	c.logger.Infof("Refund alipay payment for order: %s, amount: %f, reason: %s", orderID, refundAmount, refundReason)
	return true, nil
}

// 以下是辅助方法，在实际项目中应该使用支付宝SDK

// verifySignature 验证签名
func (c *alipayClient) verifySignature(data string, signature string) (bool, error) {
	// 解析公钥
	block, _ := pem.Decode([]byte(c.config.PublicKey))
	if block == nil {
		return false, errors.New("failed to decode public key")
	}
	
	publicKey, err := x509.ParsePKIXPublicKey(block.Bytes)
	if err != nil {
		return false, err
	}
	
	// 解码签名
	signatureBytes, err := base64.StdEncoding.DecodeString(signature)
	if err != nil {
		return false, err
	}
	
	// 验证签名
	rsaPublicKey := publicKey.(*rsa.PublicKey)
	hasher := sha256.New()
	hasher.Write([]byte(data))
	err = rsa.VerifyPKCS1v15(rsaPublicKey, crypto.SHA256, hasher.Sum(nil), signatureBytes)
	
	return err == nil, err
}

// generateSignature 生成签名
func (c *alipayClient) generateSignature(data string) (string, error) {
	// 解析私钥
	block, _ := pem.Decode([]byte(c.config.PrivateKey))
	if block == nil {
		return "", errors.New("failed to decode private key")
	}
	
	privateKey, err := x509.ParsePKCS8PrivateKey(block.Bytes)
	if err != nil {
		return "", err
	}
	
	// 生成签名
	rsaPrivateKey := privateKey.(*rsa.PrivateKey)
	hasher := sha256.New()
	hasher.Write([]byte(data))
	signatureBytes, err := rsa.SignPKCS1v15(nil, rsaPrivateKey, crypto.SHA256, hasher.Sum(nil))
	if err != nil {
		return "", err
	}
	
	return base64.StdEncoding.EncodeToString(signatureBytes), nil
}

// buildSignContent 构建签名内容
func (c *alipayClient) buildSignContent(params map[string]string) string {
	// 在实际项目中，这里应该按照支付宝的规则排序并拼接参数
	var content string
	for key, value := range params {
		if key != "sign" && key != "sign_type" && value != "" {
			content += key + "=" + value + "&"
		}
	}
	if len(content) > 0 {
		content = content[:len(content)-1]
	}
	return content
}
