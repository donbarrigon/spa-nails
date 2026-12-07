package models

import "time"

// Notification es un aviso de la campana de un usuario. El mismo aviso le
// llega como push a sus dispositivos (ver el paquete notify).
type Notification struct {
	ID     int64  `json:"id,string"`
	UserID int64  `json:"user_id,string"`
	Kind   string `json:"kind"`
	Title  string `json:"title"`
	Body   string `json:"body" db:",default"`
	// Link es la pantalla que abre, ej. /appointments/12 o /messages/3. La
	// app y la web la traducen a su propia navegación.
	Link      string     `json:"link" db:",default"`
	ReadAt    *time.Time `json:"read_at"`
	CreatedAt time.Time  `json:"created_at"`
}

// PushKind es el servicio por el que llega el push.
type PushKind string

const (
	// PushFCM es Firebase Cloud Messaging: la app en Android e iOS.
	PushFCM PushKind = "fcm"
	// PushWeb es Web Push: el navegador, también en el PC.
	PushWeb PushKind = "webpush"
)

// PushSubscription es un dispositivo de un usuario que recibe push. Endpoint
// es el token de FCM o la URL de Web Push; P256dh y Auth son las llaves con
// que se cifra el Web Push.
type PushSubscription struct {
	ID        int64     `json:"id,string"`
	UserID    int64     `json:"user_id,string"`
	Kind      PushKind  `json:"kind"`
	Endpoint  string    `json:"endpoint"`
	P256dh    *string   `json:"-" db:"p256dh"`
	Auth      *string   `json:"-"`
	Platform  string    `json:"platform" db:",default"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}
