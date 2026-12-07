package models

import (
	"time"

	"go.laravel.com/db"
)

// ConversationKind dice quiénes hablan en una conversación.
type ConversationKind string

const (
	// ConversationCustomer es la de un cliente con el spa: una por cliente.
	// La ve y responde todo el personal con conversations.viewAny.
	ConversationCustomer ConversationKind = "customer"
	// ConversationGroup es un grupo con título, interno o con clientes. Solo
	// lo crea quien tiene conversations.create.
	ConversationGroup ConversationKind = "group"
	// ConversationDirect es entre dos del personal.
	ConversationDirect ConversationKind = "direct"
)

// Conversation es un chat. En group y direct solo entran sus miembros.
type Conversation struct {
	ID   int64            `json:"id,string"`
	Kind ConversationKind `json:"kind"`
	// CustomerID es el cliente de una conversación customer.
	CustomerID    *int64     `json:"customer_id,string"`
	Title         *string    `json:"title"`
	CreatedBy     *int64     `json:"created_by,string"`
	LastMessageAt *time.Time `json:"last_message_at"`
	CreatedAt     time.Time  `json:"created_at"`
	UpdatedAt     time.Time  `json:"updated_at"`

	Members []ConversationMember `json:"members,omitzero" model:"has_many"`
}

// ConversationMember es quién está en la conversación y hasta dónde leyó.
type ConversationMember struct {
	ID             int64      `json:"id,string"`
	ConversationID int64      `json:"conversation_id,string"`
	UserID         int64      `json:"user_id,string"`
	LastReadAt     *time.Time `json:"last_read_at"`
	CreatedAt      time.Time  `json:"created_at"`
	UpdatedAt      time.Time  `json:"updated_at"`
}

// MessageKind es lo que lleva el mensaje.
type MessageKind string

const (
	MessageText  MessageKind = "text"
	MessageImage MessageKind = "image"
	MessageFile  MessageKind = "file"
	// MessageAudio es una nota de voz.
	MessageAudio MessageKind = "audio"
	// MessageSystem lo escribe la app: "Laura agregó a Ana".
	MessageSystem MessageKind = "system"
)

// Message es un mensaje de una conversación. Una foto, un archivo o una nota
// de voz van en Attachment, con Body como pie opcional.
type Message struct {
	ID             int64                    `json:"id,string"`
	ConversationID int64                    `json:"conversation_id,string"`
	UserID         *int64                   `json:"user_id,string"`
	Kind           MessageKind              `json:"kind"`
	Body           string                   `json:"body" db:",default"`
	Attachment     *db.JSON[FileAttachment] `json:"attachment"`
	CreatedAt      time.Time                `json:"created_at"`
	UpdatedAt      time.Time                `json:"updated_at"`
}

// FileAttachment es un archivo del chat en el disco privado: se descarga
// por la API, que revisa que quien lo pide esté en la conversación.
type FileAttachment struct {
	Path string `json:"path"`
	// Name es el nombre que traía el archivo, solo para mostrar.
	Name string `json:"name"`
	Mime string `json:"mime"`
	Size int64  `json:"size"`
	// DurationMS es la duración de una nota de voz.
	DurationMS int `json:"duration_ms,omitzero"`
}
