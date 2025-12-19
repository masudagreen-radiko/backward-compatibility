package backwardcompatibility

//go:generate msgp

// UserV1 represents the initial version of the user structure
type UserV1 struct {
	ID   int64  `msg:"id" msgpack:"id"`
	Name string `msg:"name" msgpack:"name"`
}

// UserV2 adds Email field (backward compatible)
type UserV2 struct {
	ID    int64  `msg:"id" msgpack:"id"`
	Name  string `msg:"name" msgpack:"name"`
	Email string `msg:"email,omitempty" msgpack:"email,omitempty"`
}

// UserV3 adds multiple new fields (backward compatible)
type UserV3 struct {
	ID        int64  `msg:"id" msgpack:"id"`
	Name      string `msg:"name" msgpack:"name"`
	Email     string `msg:"email,omitempty" msgpack:"email,omitempty"`
	Age       int    `msg:"age,omitempty" msgpack:"age,omitempty"`
	IsActive  bool   `msg:"is_active,omitempty" msgpack:"is_active,omitempty"`
	CreatedAt int64  `msg:"created_at,omitempty" msgpack:"created_at,omitempty"`
}

// ProductV1 represents initial product structure
type ProductV1 struct {
	ID    string  `msg:"id" msgpack:"id"`
	Name  string  `msg:"name" msgpack:"name"`
	Price float64 `msg:"price" msgpack:"price"`
}

// ProductV2 adds inventory tracking (backward compatible)
type ProductV2 struct {
	ID        string  `msg:"id" msgpack:"id"`
	Name      string  `msg:"name" msgpack:"name"`
	Price     float64 `msg:"price" msgpack:"price"`
	Stock     int     `msg:"stock,omitempty" msgpack:"stock,omitempty"`
	Category  string  `msg:"category,omitempty" msgpack:"category,omitempty"`
	Available bool    `msg:"available,omitempty" msgpack:"available,omitempty"`
}
