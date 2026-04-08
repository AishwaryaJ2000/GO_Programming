package main
import "testing"

func TestSub(t *testing.T) {
    tests := []struct {
        a, b, expected int
    }{
        {5, 2, 3},
        {10, 5, 5},
        {8, 3, 5},
    }

    for _, tt := range tests {
        result := Sub(tt.a, tt.b)
        if result != tt.expected {
            t.Errorf("Expected %d, got %d", tt.expected, result)
        }
    }
}