package socket

type AlertType string

const (
	Success AlertType = "success"
	Error   AlertType = "error"
	Info    AlertType = "info"
	Warning AlertType = "warning"
)

type Alert struct {
	ID      string    `json:"id"`
	Title   string    `json:"title,omitempty"`
	Message string    `json:"message"`
	Type    AlertType `json:"type"`
}

type NotificationPayload struct {
	Message      string    `json:"message"`
	Title        string    `json:"title,omitempty"`
	Type         AlertType `json:"type"`
	TargetUserID string    `json:"targetUserId,omitempty"`
	Room         string    `json:"room,omitempty"`
}
