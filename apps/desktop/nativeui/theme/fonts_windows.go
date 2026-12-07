//go:build windows

package theme

import "golang.org/x/sys/windows/registry"

func listInstalledFontNames() []string {
	const regPath = `SOFTWARE\Microsoft\Windows NT\CurrentVersion\Fonts`
	var out []string
	for _, root := range []registry.Key{registry.LOCAL_MACHINE, registry.CURRENT_USER} {
		k, err := registry.OpenKey(root, regPath, registry.QUERY_VALUE)
		if err != nil {
			continue
		}
		names, err := k.ReadValueNames(0)
		_ = k.Close()
		if err == nil {
			out = append(out, names...)
		}
	}
	return out
}
