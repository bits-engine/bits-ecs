package resource_test

import (
	"testing"

	"github.com/bits-engine/bits-ecs/resource"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type RA struct {
	X int
	Y float64
}

type RB struct {
	X int
}

type RC struct {
	value string
}

func TestResourceStorage_Register(t *testing.T) {
	rs := resource.NewResourceStorage()
	RAT := resource.Register[RA](rs)
	RBT := resource.Register[RB](rs)

	assert.Equal(t, RAT.ID(), resource.ResourceID(0))
	assert.Equal(t, RBT.ID(), resource.ResourceID(1))
}

func TestResourceStorage_SetHasRemove(t *testing.T) {
	rs := resource.NewResourceStorage()
	RAT := resource.Register[RA](rs)
	RBT := resource.Register[RB](rs)
	RCT := resource.Register[RC](rs)

	assert.False(t, resource.Has(rs, RAT))
	assert.False(t, resource.Has(rs, RBT))
	assert.False(t, resource.Has(rs, RCT))

	resource.Set(rs, RAT, RA{X: 13})
	resource.Set(rs, RBT, RB{X: 13})

	assert.True(t, resource.Has(rs, RAT))
	assert.True(t, resource.Has(rs, RBT))
	assert.False(t, resource.Has(rs, RCT))

	resource.Remove(rs, RBT)

	assert.True(t, resource.Has(rs, RAT))
	assert.False(t, resource.Has(rs, RBT))
	assert.False(t, resource.Has(rs, RCT))
}

func TestResourceStorage_SetGetUpdate(t *testing.T) {
	rs := resource.NewResourceStorage()
	RAT := resource.Register[RA](rs)
	RBT := resource.Register[RB](rs)
	RCT := resource.Register[RC](rs)

	resource.Set(rs, RAT, RA{X: 13})
	resource.Set(rs, RBT, RB{X: 76})

	ra, exists := resource.Get(rs, RAT)
	assert.True(t, exists)
	assert.Equal(t, ra.X, 13)
	assert.Equal(t, ra.Y, 0.0)

	rb, exists := resource.Get(rs, RBT)
	assert.True(t, exists)
	assert.Equal(t, rb.X, 76)

	_, exists = resource.Get(rs, RCT)
	assert.False(t, exists)

	ra.X = 100
	ra.Y = 78.78

	ra, exists = resource.Get(rs, RAT)
	assert.True(t, exists)
	assert.Equal(t, ra.X, 100)
	assert.Equal(t, ra.Y, 78.78)
}

func TestResourceStorage_GenericAPI(t *testing.T) {
	rs := resource.NewResourceStorage()
	RAT := rs.Register[RA]()
	RBT := rs.Register[RB]()
	assert.NotEqual(t, RAT.ID(), RBT.ID())

	assert.False(t, rs.Has(RAT))
	ra, exists := rs.Get(RAT)
	assert.False(t, exists)
	assert.Nil(t, ra)
	assert.False(t, rs.Remove(RAT))

	rs.Set(RAT, RA{X: 13})
	rs.Set(RBT, RB{X: 76})
	assert.True(t, rs.Has(RAT))
	assert.True(t, rs.Has(RBT))
	ra, exists = rs.Get(RAT)
	require.True(t, exists)
	require.NotNil(t, ra)
	assert.Equal(t, RA{X: 13}, *ra)
	ra.Y = 4.2
	ra, exists = rs.Get(RAT)
	assert.True(t, exists)
	assert.Equal(t, &RA{X: 13, Y: 4.2}, ra)

	rs.Set(RAT, RA{X: 100})
	ra, exists = rs.Get(RAT)
	assert.True(t, exists)
	assert.Equal(t, &RA{X: 100}, ra)

	assert.True(t, rs.Remove(RAT))
	assert.False(t, rs.Remove(RAT))
	assert.False(t, rs.Has(RAT))
	ra, exists = rs.Get(RAT)
	assert.False(t, exists)
	assert.Nil(t, ra)
	assert.True(t, rs.Has(RBT))
	rb, exists := rs.Get(RBT)
	assert.True(t, exists)
	assert.Equal(t, &RB{X: 76}, rb)
}
