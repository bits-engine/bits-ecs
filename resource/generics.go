package resource

// Remove removes resource from world.
func (rs *ResourceStorage) Remove[T any](typ *ResourceType[T]) bool {
	return Remove(rs, typ)
}

// Register registers new resource type.
func (rs *ResourceStorage) Register[T any]() *ResourceType[T] {
	return Register[T](rs)
}

// Set sets resource value in world
func (rs *ResourceStorage) Set[T any](typ *ResourceType[T], val T) {
	Set(rs, typ, val)
}

// Has checks if resource of type typ is presented in world
func (rs *ResourceStorage) Has[T any](typ *ResourceType[T]) bool {
	return Has(rs, typ)
}

// Get gets reference of resource in world.
//
// Can be used to read/write resource.
//
// If component is not presented, second return value will be false.
func (rs *ResourceStorage) Get[T any](typ *ResourceType[T]) (*T, bool) {
	return Get(rs, typ)
}
