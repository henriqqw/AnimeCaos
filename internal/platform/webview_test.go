package platform

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/wailsapp/wails/v2/pkg/options/windows"
)

// writeWebViewProfile creates a WebView2 profile as Chromium leaves it, with
// the version of the runtime that last opened it.
func writeWebViewProfile(t *testing.T, userData, lastVersion string) string {
	t.Helper()
	profile := filepath.Join(userData, "EBWebView")
	storage := filepath.Join(profile, "Default", "Local Storage", "leveldb")
	if err := os.MkdirAll(storage, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(storage, "000003.log"), []byte("animecaos-theme"), 0644); err != nil {
		t.Fatal(err)
	}
	if lastVersion != "" {
		if err := os.WriteFile(filepath.Join(profile, "Last Version"), []byte(lastVersion), 0644); err != nil {
			t.Fatal(err)
		}
	}
	return profile
}

func TestDiscardsWebViewProfileLastOpenedByANewerRuntime(t *testing.T) {
	userData := filepath.Join(t.TempDir(), "AnimeCaos.exe")
	profile := writeWebViewProfile(t, userData, "155.0.4283.62")

	discarded, err := discardProfileFromNewerRuntime(userData, "154.0.4235.10")
	if err != nil || !discarded {
		t.Fatalf("discarded=%v err=%v, want the profile of the newer Fixed Version discarded", discarded, err)
	}
	for _, path := range []string{profile, profile + ".discarded"} {
		if _, err := os.Stat(path); !os.IsNotExist(err) {
			t.Errorf("%s still exists (err=%v)", path, err)
		}
	}
	if _, err := os.Stat(userData); err != nil {
		t.Errorf("the user data folder itself was removed: %v", err)
	}
}

func TestKeepsWebViewProfileForTheSameOrANewerRuntime(t *testing.T) {
	for _, tc := range []struct{ name, lastVersion, installed string }{
		{"same runtime", "155.0.4283.62", "155.0.4283.62"},
		{"Evergreen updated past the Fixed Version", "155.0.4283.62", "158.0.4370.61"},
		{"channel name from the loader", "155.0.4283.62", "158.0.4370.61 beta"},
		{"no Evergreen found", "155.0.4283.62", ""},
		{"unreadable Last Version", "not a version", "154.0.4235.10"},
		{"no Last Version file", "", "154.0.4235.10"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			userData := filepath.Join(t.TempDir(), "AnimeCaos.exe")
			profile := writeWebViewProfile(t, userData, tc.lastVersion)

			discarded, err := discardProfileFromNewerRuntime(userData, tc.installed)
			if err != nil || discarded {
				t.Fatalf("discarded=%v err=%v, want the profile kept", discarded, err)
			}
			if _, err := os.Stat(filepath.Join(profile, "Default", "Local Storage", "leveldb", "000003.log")); err != nil {
				t.Errorf("profile data was lost: %v", err)
			}
		})
	}
}

func TestFinishesAnInterruptedProfileRemovalOnTheNextStart(t *testing.T) {
	userData := filepath.Join(t.TempDir(), "AnimeCaos.exe")
	profile := writeWebViewProfile(t, userData, "158.0.4370.61")
	leftover := filepath.Join(profile+".discarded", "Default", "Cache")
	if err := os.MkdirAll(leftover, 0755); err != nil {
		t.Fatal(err)
	}

	if discarded, err := discardProfileFromNewerRuntime(userData, "158.0.4370.61"); err != nil || discarded {
		t.Fatalf("discarded=%v err=%v, want the current profile kept", discarded, err)
	}
	if _, err := os.Stat(profile + ".discarded"); !os.IsNotExist(err) {
		t.Errorf("the profile set aside on an earlier start was kept (err=%v)", err)
	}
	if _, err := os.Stat(filepath.Join(profile, "Last Version")); err != nil {
		t.Errorf("the current profile was touched: %v", err)
	}
}

func TestOlderRuntimeComparesEachVersionPart(t *testing.T) {
	for _, tc := range []struct {
		a, b string
		want bool
	}{
		{"154.0.4235.10", "155.0.4283.62", true},
		{"155.0.4283.9", "155.0.4283.62", true}, // numeric, not text, comparison
		{"155.0.10000.0", "155.0.4283.62", false},
		{"155.0.4283.62", "155.0.4283.62", false},
		{"155.0.4283.62\n", "155.0.4283.63", true},
		{"155.0.4283", "155.0.4283.62", false},
		{"155.0.4283.62.1", "156.0.0.0", false},
		{"-1.0.0.0", "155.0.4283.62", false},
	} {
		if got := olderRuntime(tc.a, tc.b); got != tc.want {
			t.Errorf("olderRuntime(%q, %q) = %v, want %v", tc.a, tc.b, got, tc.want)
		}
	}
}

func TestWebViewUserDataDirIsTheWailsDefault(t *testing.T) {
	appData := filepath.Join("C:", "Users", "ana", "AppData", "Roaming")
	executable := filepath.Join("D:", "AnimeCaos", "AnimeCaos.exe")
	if got, want := webViewUserDataDir(appData, executable), filepath.Join(appData, "AnimeCaos.exe"); got != want {
		t.Fatalf("user data folder = %q, want %q, where earlier versions kept the profile", got, want)
	}
}

func TestWebViewMessagesTranslateEveryWailsDialog(t *testing.T) {
	translated := reflect.ValueOf(*webViewMessages())
	english := reflect.ValueOf(*windows.DefaultMessages())
	for i := 0; i < translated.NumField(); i++ {
		name := translated.Type().Field(i).Name
		text := translated.Field(i).String()
		if text == "" || text == english.Field(i).String() {
			t.Errorf("Messages.%s = %q, want a Portuguese text", name, text)
		}
	}
}
