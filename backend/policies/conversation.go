package policies

import (
	"go.laravel.com/auth"

	"app/models"
)

var conversations = models.Entity[models.Conversation]()

// ViewAnyCustomerConversation deja ver y responder las conversaciones de
// todos los clientes con el spa, con el historial de todo el personal.
func ViewAnyCustomerConversation() auth.Ability[models.User] {
	return can(permission(conversations, "viewAny"))
}

// ViewConversation deja leer y escribir en la conversación: al cliente en la
// suya con el spa, al personal con conversations.viewAny en las de los
// clientes, y a los miembros en grupos y directos. member dice si el usuario
// es miembro.
func ViewConversation(conversation *models.Conversation, member bool) auth.Ability[models.User] {
	return orAdmin(func(user *models.User) error {
		if conversation.Kind == models.ConversationCustomer {
			if conversation.CustomerID != nil && *conversation.CustomerID == user.ID {
				return nil
			}

			return auth.Allow(user.HasPermission(permission(conversations, "viewAny")))
		}

		return auth.Allow(member)
	})
}

// StartCustomerConversation deja al personal abrir la conversación de un
// cliente con el spa (ej. desde una cita).
func StartCustomerConversation() auth.Ability[models.User] { return ViewAnyCustomerConversation() }

// CreateGroup deja crear grupos, internos o con clientes.
func CreateGroup() auth.Ability[models.User] { return can(permission(conversations, "create")) }

// CreateDirect deja escribirle directo a otro del personal a quien es del
// personal.
func CreateDirect() auth.Ability[models.User] {
	return orAdmin(func(user *models.User) error {
		return auth.Allow(user.Employee != nil)
	})
}

// UpdateGroup deja cambiar el título y los miembros de un grupo a quien lo
// creó, si sigue con el permiso de crear grupos, o a quien edita todos.
func UpdateGroup(conversation *models.Conversation) auth.Ability[models.User] {
	return orAdmin(func(user *models.User) error {
		if conversation.Kind != models.ConversationGroup {
			return auth.Deny("Solo los grupos tienen título y miembros que se puedan cambiar.")
		}
		if conversation.CreatedBy != nil && *conversation.CreatedBy == user.ID &&
			user.HasPermission(permission(conversations, "create")) {
			return nil
		}

		return auth.Allow(user.HasPermission(permission(conversations, "update")))
	})
}
