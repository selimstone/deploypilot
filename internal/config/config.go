package config
import("fmt";"os";"strings")
type Config struct{Port string;DatabaseURL string;AdminAPIKey string;AgentRegistrationSecret string;AllowedOrigins []string}
func Load()(Config,error){
 c:=Config{Port:getEnv("PORT","8080"),DatabaseURL:getEnv("DATABASE_URL","postgres://deploypilot:deploypilot_dev_password@localhost:5432/deploypilot?sslmode=disable"),AdminAPIKey:getEnv("ADMIN_API_KEY",""),AgentRegistrationSecret:getEnv("AGENT_REGISTRATION_SECRET",""),AllowedOrigins:splitList(getEnv("DASHBOARD_ORIGINS","http://localhost:5173"))}
 if c.Port==""{return Config{},fmt.Errorf("PORT cannot be empty")};if c.DatabaseURL==""{return Config{},fmt.Errorf("DATABASE_URL cannot be empty")};if c.AdminAPIKey==""{return Config{},fmt.Errorf("ADMIN_API_KEY is required")};if c.AgentRegistrationSecret==""{return Config{},fmt.Errorf("AGENT_REGISTRATION_SECRET is required")};return c,nil
}
func getEnv(k,d string)string{v:=strings.TrimSpace(os.Getenv(k));if v==""{return d};return v}
func splitList(v string)[]string{p:=strings.Split(v,",");r:=make([]string,0,len(p));for _,x:=range p{if x=strings.TrimSpace(x);x!=""{r=append(r,x)}};return r}
