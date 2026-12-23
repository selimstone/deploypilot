package main
import("context";"errors";"log/slog";"net/http";"os";"os/signal";"syscall";"time";"github.com/selimstone/deploypilot/internal/api";"github.com/selimstone/deploypilot/internal/config";"github.com/selimstone/deploypilot/internal/database";"github.com/selimstone/deploypilot/internal/githubapp")
func main(){
 l:=slog.New(slog.NewJSONHandler(os.Stdout,nil));slog.SetDefault(l);cfg,err:=config.Load();if err!=nil{l.Error("configuration failed","error",err);os.Exit(1)}
 startup,cancel:=context.WithTimeout(context.Background(),20*time.Second);defer cancel();db,err:=database.New(startup,cfg.DatabaseURL);if err!=nil{l.Error("database connection failed","error",err);os.Exit(1)};defer db.Close()
 if err:=database.Migrate(startup,db);err!=nil{l.Error("database migration failed","error",err);os.Exit(1)}
 githubApp,err:=githubapp.New(githubapp.Config{AppID:cfg.GitHubAppID,PrivateKeyBase64:cfg.GitHubAppPrivateKeyBase64});if err!=nil{l.Error("GitHub App configuration failed","error",err);os.Exit(1)}
 h:=api.New(db);h=api.WithAgentRoutes(db,cfg.AgentRegistrationSecret,h);h=api.WithAgentTaskRoutes(db,cfg.AgentRegistrationSecret,h);h=api.WithAgentGitHubCredentialRoutes(db,githubApp,h);h=api.WithGitHubAppRoutes(db,githubApp,cfg.GitHubAppSlug,h);h=api.WithDeploymentRoutes(db,h);h=api.WithAdminAuth(cfg.AdminAPIKey,h);h=api.WithCORS(cfg.AllowedOrigins,h)
 srv:=&http.Server{Addr:":"+cfg.Port,Handler:h,ReadHeaderTimeout:5*time.Second,ReadTimeout:15*time.Second,WriteTimeout:2*time.Minute,IdleTimeout:60*time.Second};errs:=make(chan error,1);go func(){l.Info("control plane started","port",cfg.Port);errs<-srv.ListenAndServe()}()
 ctx,stop:=signal.NotifyContext(context.Background(),os.Interrupt,syscall.SIGTERM);defer stop();select{case err:=<-errs:if !errors.Is(err,http.ErrServerClosed){l.Error("http server failed","error",err);os.Exit(1)};case <-ctx.Done():sctx,scancel:=context.WithTimeout(context.Background(),15*time.Second);defer scancel();if err:=srv.Shutdown(sctx);err!=nil{l.Error("shutdown failed","error",err)}};l.Info("control plane stopped")
}
