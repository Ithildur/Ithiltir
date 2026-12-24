package request

// IDPath binds a numeric resource ID from the route.
type IDPath struct {
	ID int64 `path:"id" min:"1"`
}
