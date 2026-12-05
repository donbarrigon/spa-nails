package listeners

import laravel "go.laravel.com"

var All = []laravel.Listener{
	laravel.Listen(HandleExample),
	// El historial se guarda con la escritura: si falla, la escritura se deshace.
	laravel.ListenAtDispatch(RecordUserCreated),
	laravel.ListenAtDispatch(RecordUserUpdated),
}
