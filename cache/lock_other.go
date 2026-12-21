//go:build !unix

package cache

func LockFile(string) (func(), error) {
	return func() {}, nil
}
