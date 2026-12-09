package helper

import "testing"

type sampleInput struct {
	Email string `json:"email" validate:"required,email"`
	Price int    `json:"price" validate:"required,gt=0"`
}

func TestValidateStruct(t *testing.T) {
	if fields := ValidateStruct(sampleInput{Email: "user@mail.com", Price: 7000}); fields != nil {
		t.Fatalf("input valid tidak boleh error: %v", fields)
	}

	fields := ValidateStruct(sampleInput{Email: "bukan-email", Price: 0})
	if fields == nil || fields["email"] == "" || fields["price"] == "" {
		t.Fatalf("input tidak valid harus mengembalikan field errors, dapat: %v", fields)
	}
}
