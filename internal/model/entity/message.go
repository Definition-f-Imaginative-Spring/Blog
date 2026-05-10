package entity

type Message struct {
	BaseEntity
	Content     string `gorm:"type:text;not null;comment:消息内容" json:"content"`
	SenderID    int64  `gorm:"column:sender_id;type:bigint;not null;index:idx_sender_id;comment:发送者ID，0表示系统" json:"sender_id"`
	ReceiverID  int64  `gorm:"column:receiver_id;type:bigint;not null;index:idx_receiver_id;comment:接收者ID，0表示全员广播" json:"receiver_id"`
	MessageType int    `gorm:"column:message_type;type:int;not null;default:1;comment:消息类型：1=普通消息，2=系统消息" json:"message_type"`
	IsRead      int    `gorm:"column:is_read;type:int;not null;default:0;comment:是否已读：0=未读，1=已读" json:"is_read"`

	Sender   *User `gorm:"foreignKey:SenderID" json:"sender,omitempty"`
	Receiver *User `gorm:"foreignKey:ReceiverID" json:"receiver,omitempty"`
}

func (Message) TableName() string {
	return "messages"
}
