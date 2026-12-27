package keychain

import (
	"reflect"
	"testing"
)

func TestConfiguredProvidersReadsOnlySelectedKeychainFields(t *testing.T) {
	var store Store
	store.Get = func(service, key string) (string, error) {
		switch key {
		case "bitbucket.username":
			return "team", nil
		case "bitbucket.token":
			return "test-token", nil
		default:
			t.Fatalf("unexpected key %s", key)
			return "", nil
		}
	}
	got, err := store.Configured("bitbucket")
	want := []Credentials{{Provider: "bitbucket", Username: "team", Token: "test-token"}}
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v, error %v", got, err)
	}
}
