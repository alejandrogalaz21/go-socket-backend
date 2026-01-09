// ./pkg/message/message.go
// Message contract
package message

type Message struct {
	Event   string      `json:"event"`
	Payload interface{} `json:"payload"`
}
