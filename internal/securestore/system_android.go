//go:build android

package securestore

// System deliberately has no Android keyring implementation. Android callers
// must inject the Keystore-backed Store owned by the platform host.
type System struct{}

func (System) Get(string) (string, error) { return "", unavailable("get") }
func (System) Set(string, string) error   { return unavailable("set") }
func (System) Delete(string) error        { return unavailable("delete") }
