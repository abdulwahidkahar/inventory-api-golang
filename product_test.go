package main

import "testing"

func TestCreateProductRequestValidation(t *testing.T) {
	tests := []struct {
		name    string
		req     CreateProductRequest
		wantErr string
	}{
		{
			name: "valid request",
			req: CreateProductRequest{
				Name:  "Test Product",
				Stock: 10,
				Price: 19.99,
			},
			wantErr: "",
		},
		{
			name: "missing name",
			req: CreateProductRequest{
				Name:  "",
				Stock: 10,
				Price: 19.99,
			},
			wantErr: "Name is required",
		},
		{
			name: "negative stock",
			req: CreateProductRequest{
				Name:  "Test Product",
				Stock: -5,
				Price: 19.99,
			},
			wantErr: "Stock must be non-negative",
		},
		{
			name: "negative price",
			req: CreateProductRequest{
				Name:  "Test Product",
				Stock: 10,
				Price: -1.99,
			},
			wantErr: "Price must be non-negative",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			errMsg := validateCreateProductRequest(tt.req)
			if errMsg != tt.wantErr {
				t.Errorf("Expected error '%s', got '%s'", tt.wantErr, errMsg)
			}
		})
	}
}
