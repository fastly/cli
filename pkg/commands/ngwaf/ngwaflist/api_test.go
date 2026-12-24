package ngwaflist_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/fastly/go-fastly/v19/fastly"
	"github.com/fastly/go-fastly/v19/fastly/ngwaf/v1/scope"

	"github.com/fastly/cli/pkg/argparser"
	"github.com/fastly/cli/pkg/commands/ngwaf/ngwaflist"
)

func TestListEntriesFromFile(t *testing.T) {
	var got []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Entries []string `json:"entries"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Error(err)
		}
		got = body.Entries
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{}`))
	}))
	defer server.Close()

	fc, err := fastly.NewClientForEndpoint("token", server.URL)
	if err != nil {
		t.Fatal(err)
	}

	for name, content := range map[string]string{
		"no newline":   "1.2.3.4,5.6.7.8",
		"LF newline":   "1.2.3.4,5.6.7.8\n",
		"CRLF newline": "1.2.3.4,5.6.7.8\r\n",
	} {
		t.Run(name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "entries.txt")
			if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
				t.Fatal(err)
			}
			want := []string{"1.2.3.4", "5.6.7.8"}

			got = nil
			if _, err := ngwaflist.ListCreate(ngwaflist.ListCreateInput{
				CommandScope: scope.ScopeTypeAccount,
				Entries:      path,
				Name:         "name",
				Type:         "ip",
				FC:           fc,
			}); err != nil {
				t.Fatal(err)
			}
			if diff := cmp.Diff(want, got); diff != "" {
				t.Errorf("create entries mismatch (-want +got):\n%s", diff)
			}

			got = nil
			if _, err := ngwaflist.ListUpdate(ngwaflist.ListUpdateInput{
				CommandScope: scope.ScopeTypeAccount,
				Entries:      argparser.OptionalString{Optional: argparser.Optional{WasSet: true}, Value: path},
				ListID:       "id",
				FC:           fc,
			}); err != nil {
				t.Fatal(err)
			}
			if diff := cmp.Diff(want, got); diff != "" {
				t.Errorf("update entries mismatch (-want +got):\n%s", diff)
			}
		})
	}
}
