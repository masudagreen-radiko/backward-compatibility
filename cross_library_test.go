package backwardcompatibility

import (
	"bytes"
	"testing"

	"github.com/tinylib/msgp/msgp"
	"github.com/vmihailenco/msgpack/v5"
)

// TestVmihailencoToTinylibCompatibility tests that data encoded with vmihailenco/msgpack
// can be decoded by tinylib/msgp
func TestVmihailencoToTinylibCompatibility(t *testing.T) {
	t.Run("UserV3 full data", func(t *testing.T) {
		// Create data
		original := &UserV3{
			ID:        7007,
			Name:      "Grace",
			Email:     "grace@example.com",
			Age:       28,
			IsActive:  true,
			CreatedAt: 1639876543,
		}

		// Encode with vmihailenco/msgpack
		encoded, err := msgpack.Marshal(original)
		if err != nil {
			t.Fatalf("Failed to encode with vmihailenco/msgpack: %v", err)
		}

		// Decode with tinylib/msgp
		var decoded UserV3
		err = msgp.Decode(bytes.NewBuffer(encoded), &decoded)
		if err != nil {
			t.Fatalf("Failed to decode with tinylib/msgp: %v", err)
		}

		// Verify data
		if decoded.ID != original.ID {
			t.Errorf("ID mismatch: got %d, want %d", decoded.ID, original.ID)
		}
		if decoded.Name != original.Name {
			t.Errorf("Name mismatch: got %s, want %s", decoded.Name, original.Name)
		}
		if decoded.Email != original.Email {
			t.Errorf("Email mismatch: got %s, want %s", decoded.Email, original.Email)
		}
		if decoded.Age != original.Age {
			t.Errorf("Age mismatch: got %d, want %d", decoded.Age, original.Age)
		}
		if decoded.IsActive != original.IsActive {
			t.Errorf("IsActive mismatch: got %v, want %v", decoded.IsActive, original.IsActive)
		}
		if decoded.CreatedAt != original.CreatedAt {
			t.Errorf("CreatedAt mismatch: got %d, want %d", decoded.CreatedAt, original.CreatedAt)
		}

		t.Logf("✓ vmihailenco encode -> tinylib decode verified for UserV3")
	})

	t.Run("ProductV2 full data", func(t *testing.T) {
		// Create data
		original := &ProductV2{
			ID:        "prod-003",
			Name:      "Tablet",
			Price:     299.99,
			Stock:     100,
			Category:  "Electronics",
			Available: true,
		}

		// Encode with vmihailenco/msgpack
		encoded, err := msgpack.Marshal(original)
		if err != nil {
			t.Fatalf("Failed to encode with vmihailenco/msgpack: %v", err)
		}

		// Decode with tinylib/msgp
		var decoded ProductV2
		err = msgp.Decode(bytes.NewBuffer(encoded), &decoded)
		if err != nil {
			t.Fatalf("Failed to decode with tinylib/msgp: %v", err)
		}

		// Verify data
		if decoded.ID != original.ID {
			t.Errorf("ID mismatch: got %s, want %s", decoded.ID, original.ID)
		}
		if decoded.Name != original.Name {
			t.Errorf("Name mismatch: got %s, want %s", decoded.Name, original.Name)
		}
		if decoded.Price != original.Price {
			t.Errorf("Price mismatch: got %f, want %f", decoded.Price, original.Price)
		}
		if decoded.Stock != original.Stock {
			t.Errorf("Stock mismatch: got %d, want %d", decoded.Stock, original.Stock)
		}
		if decoded.Category != original.Category {
			t.Errorf("Category mismatch: got %s, want %s", decoded.Category, original.Category)
		}
		if decoded.Available != original.Available {
			t.Errorf("Available mismatch: got %v, want %v", decoded.Available, original.Available)
		}

		t.Logf("✓ vmihailenco encode -> tinylib decode verified for ProductV2")
	})
}

// TestTinylibToVmihailencoCompatibility tests that data encoded with tinylib/msgp
// can be decoded by vmihailenco/msgpack
func TestTinylibToVmihailencoCompatibility(t *testing.T) {
	t.Run("UserV3 full data", func(t *testing.T) {
		// Create data
		original := &UserV3{
			ID:        8008,
			Name:      "Heidi",
			Email:     "heidi@example.com",
			Age:       25,
			IsActive:  true,
			CreatedAt: 1639876543,
		}

		// Encode with tinylib/msgp
		var buf bytes.Buffer
		err := msgp.Encode(&buf, original)
		if err != nil {
			t.Fatalf("Failed to encode with tinylib/msgp: %v", err)
		}

		// Decode with vmihailenco/msgpack
		var decoded UserV3
		err = msgpack.Unmarshal(buf.Bytes(), &decoded)
		if err != nil {
			t.Fatalf("Failed to decode with vmihailenco/msgpack: %v", err)
		}

		// Verify data
		if decoded.ID != original.ID {
			t.Errorf("ID mismatch: got %d, want %d", decoded.ID, original.ID)
		}
		if decoded.Name != original.Name {
			t.Errorf("Name mismatch: got %s, want %s", decoded.Name, original.Name)
		}
		if decoded.Email != original.Email {
			t.Errorf("Email mismatch: got %s, want %s", decoded.Email, original.Email)
		}

		t.Logf("✓ tinylib encode -> vmihailenco decode verified for UserV3")
	})
}
