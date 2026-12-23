package api
import("net/http";"net/http/httptest";"testing"; "strings")
func TestAdminAuth(t *testing.T){called:=false;h:=WithAdminAuth("strong-secret",http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){called=true;w.WriteHeader(204)}));r:=httptest.NewRequest("GET","/api/v1/projects",nil);w:=httptest.NewRecorder();h.ServeHTTP(w,r);if w.Code!=401||called{t.Fatal("unauthenticated request was allowed")};r=httptest.NewRequest("GET","/api/v1/projects",nil);r.Header.Set("Authorization","Bearer strong-secret");w=httptest.NewRecorder();h.ServeHTTP(w,r);if w.Code!=204||!called{t.Fatal("authenticated request was rejected")}}
func TestAgentRoutesPassAdminMiddleware(t *testing.T){called:=false;h:=WithAdminAuth("secret",http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){called=true;w.WriteHeader(204)}));r:=httptest.NewRequest("GET","/api/v1/agents/me",nil);w:=httptest.NewRecorder();h.ServeHTTP(w,r);if !called||w.Code!=204{t.Fatal("agent route intercepted")}}
func TestSecureSecretEqual(t *testing.T){if !secureSecretEqual("same","same"){t.Fatal("matching secret rejected")};if secureSecretEqual("bad","same"){t.Fatal("different secret accepted")}}

func TestValidRepositoryURL(t *testing.T) {
	valid := []string{
		"https://github.com/owner/repo",
		"https://github.com/owner/repo.git",
		"https://github.com/owner-name/repo_name",
	}
	for _, value := range valid {
		if !validRepositoryURL(value) {
			t.Errorf("expected repository URL to be valid: %q", value)
		}
	}

	invalid := []string{
		"https://github.com",
		"https://github.com/owner",
		"https://github.com/owner/repo/extra",
		"https://github.com.evil.example/owner/repo",
		"https://user@github.com/owner/repo",
		"https://github.com:443/owner/repo",
		"https://github.com/owner/repo?download=1",
		"https://github.com/owner/repo#readme",
		"http://github.com/owner/repo",
	}
	for _, value := range invalid {
		if validRepositoryURL(value) {
			t.Errorf("expected repository URL to be rejected: %q", value)
		}
	}
}

func TestDecodeJSONRejectsTrailingValues(t *testing.T) {
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var payload struct {
			Name string `json:"name"`
		}
		if !decodeJSON(w, r, &payload) {
			return
		}
		writeJSON(w, http.StatusOK, payload)
	})

	req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(`{"name":"safe"} {"name":"unexpected"}`))
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected trailing JSON to be rejected, got %d", rec.Code)
	}
}
