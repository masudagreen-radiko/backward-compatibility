package backwardcompatibility

import (
	"bytes"
	"testing"

	"github.com/tinylib/msgp/msgp"
)

// TestUserV1ToV2Compatibility tests that V1 data can be read by V2
func TestUserV1ToV2Compatibility(t *testing.T) {
	// Create V1 user
	userV1 := UserV1{
		ID:   1001,
		Name: "Alice",
	}

	// Serialize with V1
	var buf bytes.Buffer
	err := msgp.Encode(&buf, &userV1)
	if err != nil {
		t.Fatalf("Failed to encode UserV1: %v", err)
	}

	// Deserialize with V2
	var userV2 UserV2
	err = msgp.Decode(&buf, &userV2)
	if err != nil {
		t.Fatalf("Failed to decode as UserV2: %v", err)
	}

	// Verify backward compatibility
	if userV2.ID != userV1.ID {
		t.Errorf("ID mismatch: got %d, want %d", userV2.ID, userV1.ID)
	}
	if userV2.Name != userV1.Name {
		t.Errorf("Name mismatch: got %s, want %s", userV2.Name, userV1.Name)
	}
	if userV2.Email != "" {
		t.Errorf("Email should be empty for V1 data, got: %s", userV2.Email)
	}

	t.Logf("✓ UserV1 → UserV2 backward compatibility verified")
}

// TestUserV1ToV3Compatibility tests that V1 data can be read by V3
func TestUserV1ToV3Compatibility(t *testing.T) {
	// Create V1 user
	userV1 := UserV1{
		ID:   2002,
		Name: "Bob",
	}

	// Serialize with V1
	var buf bytes.Buffer
	err := msgp.Encode(&buf, &userV1)
	if err != nil {
		t.Fatalf("Failed to encode UserV1: %v", err)
	}

	// Deserialize with V3
	var userV3 UserV3
	err = msgp.Decode(&buf, &userV3)
	if err != nil {
		t.Fatalf("Failed to decode as UserV3: %v", err)
	}

	// Verify backward compatibility
	if userV3.ID != userV1.ID {
		t.Errorf("ID mismatch: got %d, want %d", userV3.ID, userV1.ID)
	}
	if userV3.Name != userV1.Name {
		t.Errorf("Name mismatch: got %s, want %s", userV3.Name, userV1.Name)
	}
	if userV3.Email != "" {
		t.Errorf("Email should be empty for V1 data, got: %s", userV3.Email)
	}
	if userV3.Age != 0 {
		t.Errorf("Age should be 0 for V1 data, got: %d", userV3.Age)
	}

	t.Logf("✓ UserV1 → UserV3 backward compatibility verified")
}

// TestUserV2ToV3Compatibility tests that V2 data can be read by V3
func TestUserV2ToV3Compatibility(t *testing.T) {
	// Create V2 user
	userV2 := UserV2{
		ID:    3003,
		Name:  "Charlie",
		Email: "charlie@example.com",
	}

	// Serialize with V2
	var buf bytes.Buffer
	err := msgp.Encode(&buf, &userV2)
	if err != nil {
		t.Fatalf("Failed to encode UserV2: %v", err)
	}

	// Deserialize with V3
	var userV3 UserV3
	err = msgp.Decode(&buf, &userV3)
	if err != nil {
		t.Fatalf("Failed to decode as UserV3: %v", err)
	}

	// Verify backward compatibility
	if userV3.ID != userV2.ID {
		t.Errorf("ID mismatch: got %d, want %d", userV3.ID, userV2.ID)
	}
	if userV3.Name != userV2.Name {
		t.Errorf("Name mismatch: got %s, want %s", userV3.Name, userV2.Name)
	}
	if userV3.Email != userV2.Email {
		t.Errorf("Email mismatch: got %s, want %s", userV3.Email, userV2.Email)
	}

	t.Logf("✓ UserV2 → UserV3 backward compatibility verified")
}

// TestProductV1ToV2Compatibility tests that V1 product data can be read by V2
func TestProductV1ToV2Compatibility(t *testing.T) {
	// Create V1 product
	productV1 := ProductV1{
		ID:    "prod-001",
		Name:  "Laptop",
		Price: 999.99,
	}

	// Serialize with V1
	var buf bytes.Buffer
	err := msgp.Encode(&buf, &productV1)
	if err != nil {
		t.Fatalf("Failed to encode ProductV1: %v", err)
	}

	// Deserialize with V2
	var productV2 ProductV2
	err = msgp.Decode(&buf, &productV2)
	if err != nil {
		t.Fatalf("Failed to decode as ProductV2: %v", err)
	}

	// Verify backward compatibility
	if productV2.ID != productV1.ID {
		t.Errorf("ID mismatch: got %s, want %s", productV2.ID, productV1.ID)
	}
	if productV2.Name != productV1.Name {
		t.Errorf("Name mismatch: got %s, want %s", productV2.Name, productV1.Name)
	}
	if productV2.Price != productV1.Price {
		t.Errorf("Price mismatch: got %f, want %f", productV2.Price, productV1.Price)
	}
	if productV2.Stock != 0 {
		t.Errorf("Stock should be 0 for V1 data, got: %d", productV2.Stock)
	}

	t.Logf("✓ ProductV1 → ProductV2 backward compatibility verified")
}

// TestForwardCompatibilityV2ToV1 tests that V2 data with extra fields can be read by V1
func TestForwardCompatibilityV2ToV1(t *testing.T) {
	// Create V2 user with all fields
	userV2 := UserV2{
		ID:    4004,
		Name:  "Diana",
		Email: "diana@example.com",
	}

	// Serialize with V2
	var buf bytes.Buffer
	err := msgp.Encode(&buf, &userV2)
	if err != nil {
		t.Fatalf("Failed to encode UserV2: %v", err)
	}

	// Deserialize with V1 (should ignore extra fields)
	var userV1 UserV1
	err = msgp.Decode(&buf, &userV1)
	if err != nil {
		t.Fatalf("Failed to decode as UserV1: %v", err)
	}

	// Verify that basic fields are preserved
	if userV1.ID != userV2.ID {
		t.Errorf("ID mismatch: got %d, want %d", userV1.ID, userV2.ID)
	}
	if userV1.Name != userV2.Name {
		t.Errorf("Name mismatch: got %s, want %s", userV1.Name, userV2.Name)
	}

	t.Logf("✓ UserV2 → UserV1 forward compatibility verified (extra fields ignored)")
}

// TestRoundTripConsistency tests that data remains consistent through encode/decode cycles
func TestRoundTripConsistency(t *testing.T) {
	t.Run("UserV3 full data", func(t *testing.T) {
		data := &UserV3{
			ID:        5005,
			Name:      "Eve",
			Email:     "eve@example.com",
			Age:       30,
			IsActive:  true,
			CreatedAt: 1639876543,
		}

		// Serialize
		var buf bytes.Buffer
		err := msgp.Encode(&buf, data)
		if err != nil {
			t.Fatalf("Failed to encode: %v", err)
		}

		// Get the serialized data
		serialized := buf.Bytes()

		// Deserialize
		var decoded UserV3
		err = msgp.Decode(bytes.NewBuffer(serialized), &decoded)
		if err != nil {
			t.Fatalf("Failed to decode: %v", err)
		}

		// Re-serialize
		var buf2 bytes.Buffer
		err = msgp.Encode(&buf2, &decoded)
		if err != nil {
			t.Fatalf("Failed to re-encode: %v", err)
		}

		// Compare serialized data
		if !bytes.Equal(serialized, buf2.Bytes()) {
			t.Errorf("Round-trip inconsistency detected")
		}

		t.Logf("✓ Round-trip consistency verified for UserV3")
	})

	t.Run("ProductV2 full data", func(t *testing.T) {
		data := &ProductV2{
			ID:        "prod-002",
			Name:      "Smartphone",
			Price:     599.99,
			Stock:     50,
			Category:  "Electronics",
			Available: true,
		}

		// Serialize
		var buf bytes.Buffer
		err := msgp.Encode(&buf, data)
		if err != nil {
			t.Fatalf("Failed to encode: %v", err)
		}

		// Get the serialized data
		serialized := buf.Bytes()

		// Deserialize
		var decoded ProductV2
		err = msgp.Decode(bytes.NewBuffer(serialized), &decoded)
		if err != nil {
			t.Fatalf("Failed to decode: %v", err)
		}

		// Re-serialize
		var buf2 bytes.Buffer
		err = msgp.Encode(&buf2, &decoded)
		if err != nil {
			t.Fatalf("Failed to re-encode: %v", err)
		}

		// Compare serialized data
		if !bytes.Equal(serialized, buf2.Bytes()) {
			t.Errorf("Round-trip inconsistency detected")
		}

		t.Logf("✓ Round-trip consistency verified for ProductV2")
	})
}

// TestEmptyOptionalFields tests handling of structures with all optional fields empty
func TestEmptyOptionalFields(t *testing.T) {
	// Create V3 user with only required fields
	userV3 := UserV3{
		ID:   6006,
		Name: "Frank",
		// All optional fields are zero values
	}

	// Serialize
	var buf bytes.Buffer
	err := msgp.Encode(&buf, &userV3)
	if err != nil {
		t.Fatalf("Failed to encode UserV3: %v", err)
	}

	// Deserialize
	var decoded UserV3
	err = msgp.Decode(&buf, &decoded)
	if err != nil {
		t.Fatalf("Failed to decode UserV3: %v", err)
	}

	// Verify data integrity
	if decoded.ID != userV3.ID {
		t.Errorf("ID mismatch: got %d, want %d", decoded.ID, userV3.ID)
	}
	if decoded.Name != userV3.Name {
		t.Errorf("Name mismatch: got %s, want %s", decoded.Name, userV3.Name)
	}

	t.Logf("✓ Empty optional fields handled correctly")
}
