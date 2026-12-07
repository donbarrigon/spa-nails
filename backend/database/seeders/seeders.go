package seeders

import laravel "go.laravel.com"

// All corre en orden: los roles usan los permisos, los usuarios necesitan el
// rol customer, y el personal apunta a los servicios y extras del catálogo.
var All = []laravel.Seeder{
	{Name: "permissions", Run: permissions},
	{Name: "roles", Run: roles},
	{Name: "users", Run: users},
	{Name: "owner", Run: owner},
	{Name: "catalog", Run: catalog},
	{Name: "staff", Run: staff},
}
