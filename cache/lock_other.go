//go:build !unix

package cache

func lockFile(string) (func(), error) {
	return func() {}, nil
}
