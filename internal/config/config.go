package config
import("fmt";"os";"strings")
type Config struct {
	Port string
	DatabaseURL string
	AdminAPIKey string
	AgentRegistrationSecret string
	AllowedOrigins []string
	GitHubAppID string
	GitHubAppPrivateKeyBase64 string
	GitHubAppSlug string
}
func Load()(Config,error){
 c:=Config{Port:getEnv("PORT","8080"),DatabaseURL:getEnv("DATABASE_URL","postgres://deploypilot:deploypilot_dev_password@localhost:5432/deploypilot?sslmode=disable"),AdminAPIKey:getEnv("ADMIN_API_KEY",""),AgentRegistrationSecret:getEnv("AGENT_REGISTRATION_SECRET",""),AllowedOrigins:splitList(getEnv("DASHBOARD_ORIGINS","http://localhost:5173")),GitHubAppID:getEnv("GITHUB_APP_ID",""),GitHubAppPrivateKeyBase64:getEnv("GITHUB_APP_PRIVATE_KEY_BASE64",""),GitHubAppSlug:getEnv("GITHUB_APP_SLUG","deploypilotv22")}
 if c.Port==""{return Config{},fmt.Errorf("PORT cannot be empty")};if c.DatabaseURL==""{return Config{},fmt.Errorf("DATABASE_URL cannot be empty")};if len(c.AdminAPIKey)<32{return Config{},fmt.Errorf("ADMIN_API_KEY must be at least 32 bytes")};if c.AgentRegistrationSecret!=""&&len(c.AgentRegistrationSecret)<32{return Config{},fmt.Errorf("AGENT_REGISTRATION_SECRET must be at least 32 bytes when set")};if c.AgentRegistrationSecret!=""&&c.AdminAPIKey==c.AgentRegistrationSecret{return Config{},fmt.Errorf("ADMIN_API_KEY and AGENT_REGISTRATION_SECRET must be different")};if (c.GitHubAppID=="")!=(c.GitHubAppPrivateKeyBase64==""){return Config{},fmt.Errorf("GITHUB_APP_ID and GITHUB_APP_PRIVATE_KEY_BASE64 must be configured together")};if c.GitHubAppSlug==""{return Config{},fmt.Errorf("GITHUB_APP_SLUG cannot be empty")};return c,nil
}
func getEnv(k,d string)string{v:=strings.TrimSpace(os.Getenv(k));if v==""{return d};return v}
func splitList(v string)[]string{p:=strings.Split(v,",");r:=make([]string,0,len(p));for _,x:=range p{if x=strings.TrimSpace(x);x!=""{r=append(r,x)}};return r}
