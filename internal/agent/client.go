package agent
import("bytes";"context";"encoding/json";"errors";"fmt";"io";"log/slog";"net/http";"strings";"time")
type Client struct{cfg Config;http *http.Client}
type Task struct{ID string `json:"id"`;TaskType string `json:"task_type"`;Payload json.RawMessage `json:"payload"`}
var ErrNoTask=errors.New("no task")
func NewClient(c Config)*Client{return &Client{c,&http.Client{Timeout:25*time.Second}}}
func(c *Client)request(ctx context.Context,method,path string,in,out any)error{var body io.Reader;if in!=nil{b,e:=json.Marshal(in);if e!=nil{return e};body=bytes.NewReader(b)};req,e:=http.NewRequestWithContext(ctx,method,c.cfg.ControlPlaneURL+path,body);if e!=nil{return e};req.Header.Set("Authorization","Bearer "+c.cfg.Token);if in!=nil{req.Header.Set("Content-Type","application/json")};res,e:=c.http.Do(req);if e!=nil{return e};defer res.Body.Close();if res.StatusCode==204{return ErrNoTask};if res.StatusCode<200||res.StatusCode>=300{b,_:=io.ReadAll(io.LimitReader(res.Body,4096));return fmt.Errorf("control plane HTTP %d: %s",res.StatusCode,strings.TrimSpace(string(b)))};if out!=nil{return json.NewDecoder(io.LimitReader(res.Body,1<<20)).Decode(out)};_,_=io.Copy(io.Discard,res.Body);return nil}
func(c *Client)Verify(ctx context.Context)error{var v map[string]any;return c.request(ctx,"GET","/api/v1/agents/me",nil,&v)}
func(c *Client)PollOnce(ctx context.Context)error{var t Task;e:=c.request(ctx,"POST","/api/v1/agents/tasks/claim",map[string]any{},&t);if errors.Is(e,ErrNoTask){return nil};if e!=nil{return e};if t.ID==""{return fmt.Errorf("task response has no id")};if e=c.request(ctx,"POST","/api/v1/agents/tasks/"+t.ID+"/start",map[string]any{},nil);e!=nil{return e}
 taskCtx,cancel:=context.WithCancel(ctx);done:=make(chan struct{});go func(){defer close(done);ticker:=time.NewTicker(20*time.Second);defer ticker.Stop();for{select{case <-taskCtx.Done():return;case <-ticker.C:if e:=c.request(taskCtx,"POST","/api/v1/agents/tasks/"+t.ID+"/heartbeat",map[string]any{},nil);e!=nil&&!errors.Is(e,context.Canceled){slog.Warn("task heartbeat failed","task_id",t.ID,"error",e)}}}}()
 var result map[string]any
 switch t.TaskType{case "agent.ping":result=map[string]any{"message":"pong"};case "deployment.deploy":
  var p DeploymentTask
  if e=json.Unmarshal(t.Payload,&p);e==nil{
   gitToken:=""
   if p.GitHubInstallationID>0{
    var credential struct{Token string `json:"token"`;ExpiresAt time.Time `json:"expires_at"`}
    e=c.request(taskCtx,"POST","/api/v1/agents/tasks/"+t.ID+"/github-token",map[string]any{},&credential)
    if e==nil{
     if credential.Token==""{e=fmt.Errorf("Control Plane returned an empty GitHub installation token")}else{gitToken=credential.Token}
    }
   }
   if e==nil{result,e=c.Deploy(taskCtx,t.ID,p,gitToken)}
  };case "deployment.rollback":var p RollbackTask;if e=json.Unmarshal(t.Payload,&p);e==nil{result,e=c.Rollback(taskCtx,t.ID,p)};default:e=fmt.Errorf("unsupported task type %q",t.TaskType)}
 cancel();<-done
 if e!=nil{submitErr:=c.request(ctx,"POST","/api/v1/agents/tasks/"+t.ID+"/result",map[string]any{"status":"failed","error":e.Error(),"result":map[string]any{}},nil);if submitErr!=nil{return fmt.Errorf("task failed: %v; result submission failed: %w",e,submitErr)};return e}
 return c.request(ctx,"POST","/api/v1/agents/tasks/"+t.ID+"/result",map[string]any{"status":"succeeded","result":result},nil)}

func(c *Client)event(ctx context.Context,id,phase,level,message string){
 _=c.request(ctx,"POST","/api/v1/agents/tasks/"+id+"/events",map[string]string{"status":phase,"level":level,"message":message},nil)
}
