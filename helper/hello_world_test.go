package helper

import (
	"fmt"
	"runtime"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestMain(m *testing.M) {
	// Before
	fmt.Println("Ini sebelum unit test dimulai")
	
	m.Run()

	// After
	fmt.Println("Ini setelah unit test selesai")
}

func TestSubTest(t *testing.T) {
	t.Run("John", func(t *testing.T) {
		result := HelloWorld("John")
		require.Equal(t, "Hello John", result, "Result must be 'Hello John'")
	})
	t.Run("Jane", func(t *testing.T) {
		result := HelloWorld("Jane")
		require.Equal(t, "Hello Jane", result, "Result must be 'Hello Jane'")
	})
}

func TestHelloWorldTable(t *testing.T) {
	tests := []struct {
		name string
		request string
		expected string
	}{
		{
			name: "HelloWorld(John)",
			request: "John",
			expected: "Hello John",
		},
		{
			name: "HelloWorld(Jane)",
			request: "Jane",
			expected: "Hello Jane",
		},
		{
			name: "HelloWorld(Michael)",
			request: "Michael",
			expected: "Hello Michael",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			result := HelloWorld(test.request)
			require.Equal(t, test.expected, result, fmt.Sprintf("Result must be '%s'", test.expected))
		})
	}
}

func TestHelloWorld(t *testing.T) {
	result := HelloWorld("John Doe")

	if result != "Hello John Doe" {
		t.Error("Result must be 'Hello John Doe'")
	}

	fmt.Println("TestHeloWorld done")
}

func TestHelloWorldJane(t *testing.T) {
	result := HelloWorld("Jane Doe")

	if result != "Hello Jane Doe" {
		t.Fatal("Result must be 'Hello Jane Doe'")
	}

	fmt.Println("TestHeloWorldJane done")
}

func TestHelloWorldAssert(t *testing.T) {
	result := HelloWorld("John")
	assert.Equal(t, "Hello John", result, "Result must be 'Hello John'")
	fmt.Println("TestHelloWorldAssert done")
}

func TestHelloWorldRequire(t *testing.T) {
	result := HelloWorld("John")
	require.Equal(t, "Hello John", result, "Result must be 'Hello John'")
	fmt.Println("TestHelloWorldAssert done")
}

func TestSkip(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("This test is only running on Windows")
	}

	result := HelloWorld("John Doe")
	require.Equal(t, "Hello John Doe", result, "Result must be 'Hello John Doe'")
}

func BenchmarkHelloWorld(b *testing.B) {
	for i := 0; i < b.N; i++ {
		HelloWorld("John Doe")
	}
}

func BenchmarkHelloWorldJane(b *testing.B) {
	for i := 0; i < b.N; i++ {
		HelloWorld("Jane Doe")
	}
}

func BenchmarkSub(b *testing.B) {
	b.Run("John Doe", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			HelloWorld("John Doe")
		}
	})
	b.Run("Jane Doe", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			HelloWorld("Jane Doe")
		}
	})
}

func BenchmarkTable(b *testing.B) {
	benchmarks := []struct{
		name string
		request string
	}{
		{
			name: "HelloWorld(John)",
			request: "John",
		},
		{
			name: "HelloWorld(Jane)",
			request: "Jane",
		},
		{
			name: "HelloWorld(Michael)",
			request: "Michael",
		},
	}

	for _, benchmark := range benchmarks {
		b.Run(benchmark.name, func(b *testing.B) {
			for i := 0; i < b.N; i++ {
				HelloWorld(benchmark.request)
			}
		})
	}
}