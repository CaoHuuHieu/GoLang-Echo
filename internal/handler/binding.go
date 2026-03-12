// internal/handler/binding.go
package handler

// CreateUserRequest represents the request body for creating a user
// Tags define how fields are bound from different sources
type CreateUserRequest struct {
	// json tag binds from JSON body
	Name     string `json:"name" validate:"required,min=2,max=100"`
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required,min=8"`
	Age      int    `json:"age" validate:"gte=0,lte=150"`
	Role     string `json:"role" validate:"oneof=user admin moderator"`

	// query tag binds from query string
	Referral string `query:"ref"`

	// param tag binds from path parameters
	// Note: Usually path params are handled separately
}

// UpdateUserRequest demonstrates partial updates
// Pointer types allow distinguishing between missing and zero values
type UpdateUserRequest struct {
	Name  *string `json:"name" validate:"omitempty,min=2,max=100"`
	Email *string `json:"email" validate:"omitempty,email"`
	Age   *int    `json:"age" validate:"omitempty,gte=0,lte=150"`
}
