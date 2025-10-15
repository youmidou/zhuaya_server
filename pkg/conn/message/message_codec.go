package message

// 消息 编解码器
type MessageCodec interface {
	IsCompressionEnabled() bool
	Encode(message *Message) ([]byte, error)
	Decode(data []byte) (*Message, error)
}
