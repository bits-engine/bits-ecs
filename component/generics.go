package component

import "github.com/bits-engine/bits-ecs/entity"

// Set sets new component value for entity
func (cs *ComponentStorage) Set[T any](ent entity.Entity, typ *ComponentType[T], val T) {
	Set(cs, ent, typ, val)
}

// SetMany sets multiple components for entity at once. Uses [With] to create componentSetters
func (cs *ComponentStorage) SetMany(ent entity.Entity, setters ...componentSetter) {
	SetMany(cs, ent, setters...)
}

// Get gets reference of entity's component.
//
// Can be used to read/write component.
//
// If component is not presented on entity, second return value will be false.
func (cs *ComponentStorage) Get[T any](ent entity.Entity, typ *ComponentType[T]) (*T, bool) {
	return Get(cs, ent, typ)
}

// RemoveAll removes all components from entity.
func (cs *ComponentStorage) RemoveAll(ent entity.Entity) {
	RemoveAll(cs, ent)
}

// Remove removes component for entity.
func (cs *ComponentStorage) Remove[T any](ent entity.Entity, typ *ComponentType[T]) bool {
	return Remove(cs, ent, typ)
}

// Has checks if entity has component.
func (cs *ComponentStorage) Has[T any](ent entity.Entity, typ *ComponentType[T]) bool {
	return Has(cs, ent, typ)
}

// Register registers new type of component in component storage.
func (cs *ComponentStorage) Register[T any]() *ComponentType[T] {
	return Register[T](cs)
}

// Query searches all matching entities within passed filter by filterID.
func (cs *ComponentStorage) Query(filterID FilterID) *queryResult {
	return Query(cs, filterID)
}

// Field retrieves component from current entity in [queryResult]
func (qr *queryResult) Field[T any](typ *ComponentType[T]) (*T, bool) {
	return Field(qr, typ)
}

// RegisterFilter registrates a new [Filter] inside [ComponentStorage].
//
// Returned [FilterID] is used to actually query with this filter.
func (cs *ComponentStorage) RegisterFilter(f *Filter) FilterID {
	return RegisterFilter(cs, f)
}
