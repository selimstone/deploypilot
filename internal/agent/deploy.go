package agent
import("context";"fmt";"io";"net";"net/http";"net/url";"os";"os/exec";"path/filepath";"regexp";"strconv";"strings";"time")
type DeploymentTask struct{DeploymentID string `json:"deployment_id"`;ProjectID string `json:"project_id"`;RepositoryURL string `json:"repository_url"`;CommitSHA string `json:"commit_sha"`;ContainerPort int `json:"container_port"`;HostPort int `json:"host_port"`;HealthCheckPath string `json:"health_check_path"`;ImageRef string `json:"image_ref"`}
type RollbackTask struct{DeploymentID string `json:"deployment_id"`;ProjectID string `json:"project_id"`;TargetImageRef string `json:"target_image_ref"`;TargetContainerName string `json:"target_container_name"`;ContainerPort int `json:"container_port"`;HostPort int `json:"host_port"`;HealthCheckPath string `json:"health_check_path"`}
var idRE=regexp.MustCompile(`(?i)^[a-f0-9]{8}-[a-f0-9]{4}-[a-f0-9]{4}-[a-f0-9]{4}-[a-f0-9]{12}$`)
var shaRE=regexp.MustCompile(`(?i)^[a-f0-9]{7,64}$`)
var imageRE=regexp.MustCompile(`^[a-z0-9][a-z0-9._/-]*:[a-z0-9][a-z0-9._-]*$`)
func(c *Client)Deploy(ctx context.Context,task string,p DeploymentTask)(map[string]any,error){if !idRE.MatchString(p.ProjectID)||!idRE.MatchString(p.DeploymentID)||!shaRE.MatchString(p.CommitSHA)||!validRepo(p.RepositoryURL)||!imageRE.MatchString(p.ImageRef)||p.ContainerPort<1||p.ContainerPort>65535||p.HostPort<0||p.HostPort>65535||!strings.HasPrefix(p.HealthCheckPath,"/")||strings.Contains(p.HealthCheckPath,".."){return nil,fmt.Errorf("invalid deployment task configuration")}
 c.event(ctx,task,"","info","Preparing source checkout");dir,e:=os.MkdirTemp(c.cfg.WorkDir,"deploypilot-");if e!=nil{return nil,e};defer os.RemoveAll(dir);ctx,cancel:=context.WithTimeout(ctx,25*time.Minute);defer cancel()
 if out,e:=run(ctx,"","git","clone","--depth=1",p.RepositoryURL,dir);e!=nil{return nil,cmdErr("git clone",out,e)}
 if out,e:=run(ctx,dir,"git","fetch","--depth=1","origin",p.CommitSHA);e!=nil{return nil,cmdErr("git fetch",out,e)}
 if out,e:=run(ctx,dir,"git","checkout","--detach",p.CommitSHA);e!=nil{return nil,cmdErr("git checkout",out,e)}
 if st,e:=os.Stat(filepath.Join(dir,"Dockerfile"));e!=nil||st.IsDir(){return nil,fmt.Errorf("repository root Dockerfile is required")}
 c.event(ctx,task,"","info","Building Docker image")
 if out,e:=run(ctx,dir,"docker","build","--pull","-t",p.ImageRef,".");e!=nil{return nil,cmdErr("docker build",out,e)}
 c.event(ctx,task,"built","info","Docker image built successfully");old,e:=projectContainers(ctx,p.ProjectID);if e!=nil{return nil,e};if e=stop(ctx,old);e!=nil{return nil,e}
 name:="dp-"+strings.ReplaceAll(p.DeploymentID,"-","")[:12];args:=[]string{"run","-d","--name",name,"--restart","unless-stopped","--label","com.deploypilot.project_id="+p.ProjectID,"--label","com.deploypilot.deployment_id="+p.DeploymentID}
 c.event(ctx,task,"deploying","info","Replacing project container");if p.HostPort==0{args=append(args,"-p",fmt.Sprintf("0.0.0.0::%d",p.ContainerPort))}else{args=append(args,"-p",fmt.Sprintf("0.0.0.0:%d:%d",p.HostPort,p.ContainerPort))};args=append(args,p.ImageRef)
 if out,e:=run(ctx,"", "docker",args...);e!=nil{_ = start(ctx,old);return nil,cmdErr("docker run",out,e)}
 port:=p.HostPort;if port==0{port,e=getPort(ctx,name,p.ContainerPort);if e!=nil{restore(ctx,name,old);return nil,e}}
 if e=health(ctx,port,p.HealthCheckPath,90*time.Second);e!=nil{restore(ctx,name,old);return nil,fmt.Errorf("health check failed, previous container restarted: %w",e)}
 c.event(ctx,task,"deploying","info","Health check passed; application is available");return map[string]any{"image_ref":p.ImageRef,"container_name":name,"public_url":publicURL(c.cfg.PublicHost,port)},nil
}
func(c *Client)Rollback(ctx context.Context,task string,p RollbackTask)(map[string]any,error){if !idRE.MatchString(p.ProjectID)||!idRE.MatchString(p.DeploymentID)||!imageRE.MatchString(p.TargetImageRef)||!regexp.MustCompile(`^dp-[a-f0-9]{12}$`).MatchString(p.TargetContainerName)||p.ContainerPort<1||p.ContainerPort>65535||p.HostPort<0||p.HostPort>65535{return nil,fmt.Errorf("invalid rollback task")}
 if !regexp.MustCompile(`^dp-[a-f0-9]{12}package agent
import("context";"fmt";"io";"net";"net/http";"net/url";"os";"os/exec";"path/filepath";"regexp";"strconv";"strings";"time")
type DeploymentTask struct{DeploymentID string `json:"deployment_id"`;ProjectID string `json:"project_id"`;RepositoryURL string `json:"repository_url"`;CommitSHA string `json:"commit_sha"`;ContainerPort int `json:"container_port"`;HostPort int `json:"host_port"`;HealthCheckPath string `json:"health_check_path"`;ImageRef string `json:"image_ref"`}
type RollbackTask struct{DeploymentID string `json:"deployment_id"`;ProjectID string `json:"project_id"`;TargetImageRef string `json:"target_image_ref"`;TargetContainerName string `json:"target_container_name"`;ContainerPort int `json:"container_port"`;HostPort int `json:"host_port"`;HealthCheckPath string `json:"health_check_path"`}
var idRE=regexp.MustCompile(`(?i)^[a-f0-9]{8}-[a-f0-9]{4}-[a-f0-9]{4}-[a-f0-9]{4}-[a-f0-9]{12}$`)
var shaRE=regexp.MustCompile(`(?i)^[a-f0-9]{7,64}$`)
var imageRE=regexp.MustCompile(`^[a-z0-9][a-z0-9._/-]*:[a-z0-9][a-z0-9._-]*$`)
func(c *Client)Deploy(ctx context.Context,task string,p DeploymentTask)(map[string]any,error){if !idRE.MatchString(p.ProjectID)||!idRE.MatchString(p.DeploymentID)||!shaRE.MatchString(p.CommitSHA)||!validRepo(p.RepositoryURL)||!imageRE.MatchString(p.ImageRef)||p.ContainerPort<1||p.ContainerPort>65535||p.HostPort<0||p.HostPort>65535||!strings.HasPrefix(p.HealthCheckPath,"/")||strings.Contains(p.HealthCheckPath,".."){return nil,fmt.Errorf("invalid deployment task configuration")}
 c.event(ctx,task,"","info","Preparing source checkout");dir,e:=os.MkdirTemp(c.cfg.WorkDir,"deploypilot-");if e!=nil{return nil,e};defer os.RemoveAll(dir);ctx,cancel:=context.WithTimeout(ctx,25*time.Minute);defer cancel()
 if out,e:=run(ctx,"","git","clone","--depth=1",p.RepositoryURL,dir);e!=nil{return nil,cmdErr("git clone",out,e)}
 if out,e:=run(ctx,dir,"git","fetch","--depth=1","origin",p.CommitSHA);e!=nil{return nil,cmdErr("git fetch",out,e)}
 if out,e:=run(ctx,dir,"git","checkout","--detach",p.CommitSHA);e!=nil{return nil,cmdErr("git checkout",out,e)}
 if st,e:=os.Stat(filepath.Join(dir,"Dockerfile"));e!=nil||st.IsDir(){return nil,fmt.Errorf("repository root Dockerfile is required")}
 c.event(ctx,task,"","info","Building Docker image")
 if out,e:=run(ctx,dir,"docker","build","--pull","-t",p.ImageRef,".");e!=nil{return nil,cmdErr("docker build",out,e)}
 c.event(ctx,task,"built","info","Docker image built successfully");old,e:=projectContainers(ctx,p.ProjectID);if e!=nil{return nil,e};if e=stop(ctx,old);e!=nil{return nil,e}
 name:="dp-"+strings.ReplaceAll(p.DeploymentID,"-","")[:12];args:=[]string{"run","-d","--name",name,"--restart","unless-stopped","--label","com.deploypilot.project_id="+p.ProjectID,"--label","com.deploypilot.deployment_id="+p.DeploymentID}
 c.event(ctx,task,"deploying","info","Replacing project container");if p.HostPort==0{args=append(args,"-p",fmt.Sprintf("0.0.0.0::%d",p.ContainerPort))}else{args=append(args,"-p",fmt.Sprintf("0.0.0.0:%d:%d",p.HostPort,p.ContainerPort))};args=append(args,p.ImageRef)
 if out,e:=run(ctx,"", "docker",args...);e!=nil{_ = start(ctx,old);return nil,cmdErr("docker run",out,e)}
 port:=p.HostPort;if port==0{port,e=getPort(ctx,name,p.ContainerPort);if e!=nil{restore(ctx,name,old);return nil,e}}
 if e=health(ctx,port,p.HealthCheckPath,90*time.Second);e!=nil{restore(ctx,name,old);return nil,fmt.Errorf("health check failed, previous container restarted: %w",e)}
 c.event(ctx,task,"deploying","info","Health check passed; application is available");return map[string]any{"image_ref":p.ImageRef,"container_name":name,"public_url":publicURL(c.cfg.PublicHost,port)},nil
}
func(c *Client)Rollback(ctx context.Context,task string,p RollbackTask)(map[string]any,error){if !idRE.MatchString(p.ProjectID)||!idRE.MatchString(p.DeploymentID)||!imageRE.MatchString(p.TargetImageRef)||!regexp.MustCompile(`^dp-[a-f0-9]{12}$`).MatchString(p.TargetContainerName)||p.ContainerPort<1||p.ContainerPort>65535||p.HostPort<0||p.HostPort>65535{return nil,fmt.Errorf("invalid rollback task")}
 ).MatchString(p.TargetContainerName){return nil,fmt.Errorf("invalid rollback container name")};c.event(ctx,task,"rolling_back","warn","Restoring previous healthy container");current,e:=projectContainers(ctx,p.ProjectID);if e!=nil{return nil,e};if e=stop(ctx,current);e!=nil{return nil,e};if out,e:=run(ctx,"","docker","start",p.TargetContainerName);e!=nil{_=start(ctx,current);return nil,cmdErr("docker start",out,e)}
 port:=p.HostPort;if port==0{port,e=getPort(ctx,p.TargetContainerName,p.ContainerPort);if e!=nil{_,_=run(ctx,"","docker","stop",p.TargetContainerName);_=start(ctx,current);return nil,e}}
 if e=health(ctx,port,p.HealthCheckPath,60*time.Second);e!=nil{_=run(ctx,"","docker","stop",p.TargetContainerName);_=start(ctx,current);return nil,e};c.event(ctx,task,"rolling_back","info","Previous container passed health check");return map[string]any{"image_ref":p.TargetImageRef,"container_name":p.TargetContainerName,"public_url":publicURL(c.cfg.PublicHost,port)},nil
}
func run(ctx context.Context,dir,name string,args ...string)([]byte,error){cmd:=exec.CommandContext(ctx,name,args...);if dir!=""{cmd.Dir=dir};out,e:=cmd.CombinedOutput();if len(out)>24000{out=out[len(out)-24000:]};return out,e}
func cmdErr(name string,out []byte,e error)error{return fmt.Errorf("%s: %w: %s",name,e,strings.TrimSpace(string(out)))}
func projectContainers(ctx context.Context,id string)([]string,error){out,e:=run(ctx,"","docker","ps","-q","--filter","label=com.deploypilot.project_id="+id);if e!=nil{return nil,cmdErr("docker ps",out,e)};lines:=strings.Split(strings.TrimSpace(string(out)),"\n");v:=[]string{};for _,x:=range lines{if x=strings.TrimSpace(x);x!=""{v=append(v,x)}};return v,nil}
func stop(ctx context.Context,ids []string)error{for _,id:=range ids{if out,e:=run(ctx,"","docker","stop","--time","10",id);e!=nil{return cmdErr("docker stop",out,e)}};return nil}
func start(ctx context.Context,ids []string)error{for _,id:=range ids{if out,e:=run(ctx,"","docker","start",id);e!=nil{return cmdErr("docker start",out,e)}};return nil}
func restore(ctx context.Context,name string,old []string){_,_,_=run(ctx,"","docker","stop",name);_,_,_=run(ctx,"","docker","rm",name);_=start(ctx,old)}
func getPort(ctx context.Context,name string,containerPort int)(int,error){out,e:=run(ctx,"","docker","port",name,fmt.Sprintf("%d/tcp",containerPort));if e!=nil{return 0,cmdErr("docker port",out,e)};for _,line:=range strings.Split(strings.TrimSpace(string(out)),"\n"){_,p,e:=net.SplitHostPort(strings.TrimSpace(line));if e==nil{n,err:=strconv.Atoi(p);if err==nil&&n>0{return n,nil}}};return 0,fmt.Errorf("published port unavailable")}
func health(ctx context.Context,port int,path string,timeout time.Duration)error{client:=&http.Client{Timeout:3*time.Second,CheckRedirect:func(*http.Request,[]*http.Request)error{return http.ErrUseLastResponse}};target:=fmt.Sprintf("http://127.0.0.1:%d%s",port,path);until:=time.Now().Add(timeout);var last error;for time.Now().Before(until){req,_:=http.NewRequestWithContext(ctx,"GET",target,nil);res,e:=client.Do(req);if e==nil{_,_=io.Copy(io.Discard,res.Body);_=res.Body.Close();if res.StatusCode>=200&&res.StatusCode<400{return nil};last=fmt.Errorf("health endpoint returned %d",res.StatusCode)}else{last=e};select{case <-ctx.Done():return ctx.Err();case <-time.After(2*time.Second):}};return last}
func publicURL(host string,port int)string{if strings.Contains(host,":"){return "http://["+host+"]:"+strconv.Itoa(port)};return "http://"+net.JoinHostPort(host,strconv.Itoa(port))}
func validRepo(raw string)bool{u,e:=url.ParseRequestURI(raw);if e!=nil||u.Scheme!="https"||!strings.EqualFold(u.Host,"github.com")||u.User!=nil||u.RawQuery!=""||u.Fragment!=""{return false};p:=strings.Split(strings.Trim(u.Path,"/"),"/");return len(p)==2&&p[0]!=""&&p[1]!=""}
