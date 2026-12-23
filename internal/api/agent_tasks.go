package api

import(
 "encoding/json"
 "errors"
 "net/http"
 "strings"
 "time"
 "github.com/jackc/pgx/v5"
 "github.com/jackc/pgx/v5/pgtype"
 "github.com/jackc/pgx/v5/pgxpool"
)
type agentTaskRoutes struct{db *pgxpool.Pool;secret string}
type taskRecord struct{ID string `json:"id"`;AgentID string `json:"agent_id"`;TaskType string `json:"task_type"`;Payload json.RawMessage `json:"payload"`;Status string `json:"status"`;AttemptCount int `json:"attempt_count"`;MaxAttempts int `json:"max_attempts"`;LeaseExpiresAt *time.Time `json:"lease_expires_at,omitempty"`;Result json.RawMessage `json:"result,omitempty"`;Error string `json:"error,omitempty"`;CreatedAt time.Time `json:"created_at"`;UpdatedAt time.Time `json:"updated_at"`}
func WithAgentTaskRoutes(db *pgxpool.Pool,secret string,next http.Handler)http.Handler{a:=agentTaskRoutes{db,secret};return http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
 p:=r.URL.Path
 if p=="/api/v1/agents/tasks/claim"{if r.Method!=http.MethodPost{writeAgentErr(w,405,"method_not_allowed","POST required");return};a.claim(w,r);return}
 if strings.HasPrefix(p,"/api/v1/agents/tasks/"){rest:=strings.TrimPrefix(p,"/api/v1/agents/tasks/");parts:=strings.Split(rest,"/");if len(parts)!=2||!validUUID(parts[0]){writeAgentErr(w,404,"not_found","Task route not found");return};switch parts[1]{case "start":a.start(w,r,parts[0]);case "heartbeat":a.heartbeat(w,r,parts[0]);case "result":a.result(w,r,parts[0]);case "events":a.event(w,r,parts[0]);default:writeAgentErr(w,404,"not_found","Task route not found")};return}
 if strings.HasPrefix(p,"/api/v1/agents/"){parts:=strings.Split(strings.TrimPrefix(p,"/api/v1/agents/"),"/");if len(parts)==2&&validUUID(parts[0])&&parts[1]=="tasks"{if r.Method==http.MethodPost{a.create(w,r,parts[0])}else if r.Method==http.MethodGet{a.list(w,r,parts[0])}else{writeAgentErr(w,405,"method_not_allowed","GET or POST required")};return}}
 next.ServeHTTP(w,r)
})}
func(a agentTaskRoutes)admin(w http.ResponseWriter,r *http.Request)bool{if !secureSecretEqual(r.Header.Get("X-Registration-Secret"),a.secret){writeAgentErr(w,401,"unauthorized","Invalid registration secret");return false};return true}
func(a agentTaskRoutes)agent(w http.ResponseWriter,r *http.Request)(string,bool){token:=readBearerToken(r);if token==""{writeAgentErr(w,401,"unauthorized","Bearer token required");return "",false};var id string;err:=a.db.QueryRow(r.Context(),`UPDATE agents SET last_seen_at=NOW() WHERE token_hash=encode(digest($1,'sha256'),'hex') AND status='active' RETURNING id::text`,token).Scan(&id);if errors.Is(err,pgx.ErrNoRows){writeAgentErr(w,401,"invalid_agent_token","Invalid or revoked agent token");return "",false};if err!=nil{writeAgentErr(w,500,"database_error","Agent authentication failed");return "",false};return id,true}
func(a agentTaskRoutes)create(w http.ResponseWriter,r *http.Request,agentID string){if !a.admin(w,r){return};var in struct{TaskType string `json:"task_type"`;Payload json.RawMessage `json:"payload"`};if !decodeAgent(w,r,&in){return};if in.TaskType!="agent.ping"{writeAgentErr(w,400,"unsupported_task","Only agent.ping is enabled through this endpoint");return};payload:=in.Payload;if len(payload)==0{payload=[]byte("{}")};var x taskRecord;var lease pgtype.Timestamptz;var result []byte;var errText pgtype.Text
 err:=a.db.QueryRow(r.Context(),`INSERT INTO agent_tasks(agent_id,task_type,payload) VALUES($1::uuid,$2,$3::jsonb) RETURNING id::text,agent_id::text,task_type,payload,status,attempt_count,max_attempts,lease_expires_at,result,error,created_at,updated_at`,agentID,in.TaskType,string(payload)).Scan(&x.ID,&x.AgentID,&x.TaskType,&x.Payload,&x.Status,&x.AttemptCount,&x.MaxAttempts,&lease,&result,&errText,&x.CreatedAt,&x.UpdatedAt);if err!=nil{writeAgentErr(w,500,"database_error","Could not create task");return};writeAgentJSON(w,201,x)}
func(a agentTaskRoutes)list(w http.ResponseWriter,r *http.Request,agentID string){if !a.admin(w,r){return};rows,err:=a.db.Query(r.Context(),`SELECT id::text,agent_id::text,task_type,payload,status,attempt_count,max_attempts,lease_expires_at,result,error,created_at,updated_at FROM agent_tasks WHERE agent_id=$1::uuid ORDER BY created_at DESC LIMIT 100`,agentID);if err!=nil{writeAgentErr(w,500,"database_error","Could not list tasks");return};defer rows.Close();items:=make([]taskRecord,0);for rows.Next(){x,e:=scanTask(rows);if e!=nil{writeAgentErr(w,500,"database_error","Could not read tasks");return};items=append(items,x)};writeAgentJSON(w,200,map[string]any{"tasks":items})}
type taskScanner interface{Scan(...any)error}
func scanTask(row taskScanner)(taskRecord,error){var x taskRecord;var payload,result []byte;var lease pgtype.Timestamptz;var errText pgtype.Text;err:=row.Scan(&x.ID,&x.AgentID,&x.TaskType,&payload,&x.Status,&x.AttemptCount,&x.MaxAttempts,&lease,&result,&errText,&x.CreatedAt,&x.UpdatedAt);if err!=nil{return x,err};x.Payload=payload;if len(result)>0{x.Result=result};if lease.Valid{x.LeaseExpiresAt=&lease.Time};if errText.Valid{x.Error=errText.String};return x,nil}
func(a agentTaskRoutes)claim(w http.ResponseWriter,r *http.Request){agentID,ok:=a.agent(w,r);if !ok{return};tx,err:=a.db.Begin(r.Context());if err!=nil{writeAgentErr(w,500,"database_error","Could not claim task");return};defer tx.Rollback(r.Context());_,err=tx.Exec(r.Context(),`WITH expired AS (
 UPDATE agent_tasks
 SET status=CASE WHEN attempt_count>=max_attempts THEN 'failed' ELSE 'queued' END,
     lease_expires_at=NULL, updated_at=NOW(),
     completed_at=CASE WHEN attempt_count>=max_attempts THEN NOW() ELSE NULL END
 WHERE agent_id=$1::uuid AND status IN ('leased','running') AND lease_expires_at<=NOW()
 RETURNING payload,status
)
UPDATE deployments d
SET status='failed', error='Agent task lease expired after maximum attempts',
    finished_at=NOW(), updated_at=NOW()
FROM expired e
WHERE e.status='failed' AND e.payload->>'deployment_id'=d.id::text`,agentID);if err!=nil{writeAgentErr(w,500,"database_error","Could not recover expired tasks");return}
 x,err:=scanTask(tx.QueryRow(r.Context(),`WITH candidate AS(SELECT id FROM agent_tasks WHERE agent_id=$1::uuid AND status='queued' AND attempt_count<max_attempts ORDER BY created_at LIMIT 1 FOR UPDATE SKIP LOCKED) UPDATE agent_tasks t SET status='leased',attempt_count=t.attempt_count+1,lease_expires_at=NOW()+INTERVAL '60 seconds',updated_at=NOW() FROM candidate WHERE t.id=candidate.id RETURNING t.id::text,t.agent_id::text,t.task_type,t.payload,t.status,t.attempt_count,t.max_attempts,t.lease_expires_at,t.result,t.error,t.created_at,t.updated_at`,agentID));if errors.Is(err,pgx.ErrNoRows){_=tx.Commit(r.Context());w.WriteHeader(204);return};if err!=nil{writeAgentErr(w,500,"database_error","Could not claim task");return};if err=tx.Commit(r.Context());err!=nil{writeAgentErr(w,500,"database_error","Could not commit task");return};writeAgentJSON(w,200,x)}
func(a agentTaskRoutes)update(w http.ResponseWriter,r *http.Request,id,mode string){agentID,ok:=a.agent(w,r);if !ok{return};var status string;var err error
 switch mode{case "start":err=a.db.QueryRow(r.Context(),`UPDATE agent_tasks SET status='running',started_at=COALESCE(started_at,NOW()),lease_expires_at=NOW()+INTERVAL '60 seconds',updated_at=NOW() WHERE id=$1::uuid AND agent_id=$2::uuid AND status='leased' AND lease_expires_at>NOW() RETURNING status`,id,agentID).Scan(&status)
 case "heartbeat":var expiry time.Time;err=a.db.QueryRow(r.Context(),`UPDATE agent_tasks SET lease_expires_at=NOW()+INTERVAL '60 seconds',updated_at=NOW() WHERE id=$1::uuid AND agent_id=$2::uuid AND status IN ('leased','running') AND lease_expires_at>NOW() RETURNING lease_expires_at`,id,agentID).Scan(&expiry);if err==nil{writeAgentJSON(w,200,map[string]any{"lease_expires_at":expiry});return}}
 if errors.Is(err,pgx.ErrNoRows){writeAgentErr(w,409,"task_lease_conflict","Task is not leased to this agent or its lease expired");return};if err!=nil{writeAgentErr(w,500,"database_error","Could not update task");return};writeAgentJSON(w,200,map[string]string{"id":id,"status":status})}
func(a agentTaskRoutes)start(w http.ResponseWriter,r *http.Request,id string){
 if r.Method!=http.MethodPost{writeAgentErr(w,405,"method_not_allowed","POST required");return}
 agentID,ok:=a.agent(w,r);if !ok{return}
 tx,e:=a.db.Begin(r.Context());if e!=nil{writeAgentErr(w,500,"database_error","Could not start task");return};defer tx.Rollback(r.Context())
 var taskType,deployID string
 e=tx.QueryRow(r.Context(),`UPDATE agent_tasks SET status='running',started_at=COALESCE(started_at,NOW()),lease_expires_at=NOW()+INTERVAL '60 seconds',updated_at=NOW() WHERE id=$1::uuid AND agent_id=$2::uuid AND status='leased' AND lease_expires_at>NOW() RETURNING task_type,COALESCE(payload->>'deployment_id','')`,id,agentID).Scan(&taskType,&deployID)
 if errors.Is(e,pgx.ErrNoRows){writeAgentErr(w,409,"task_lease_conflict","Task is not leased to this agent or lease expired");return};if e!=nil{writeAgentErr(w,500,"database_error","Could not start task");return}
 if strings.HasPrefix(taskType,"deployment.")&&validUUID(deployID){status:="building";if taskType=="deployment.rollback"{status="rolling_back"};_,e=tx.Exec(r.Context(),`UPDATE deployments SET status=$2,started_at=COALESCE(started_at,NOW()),updated_at=NOW() WHERE id=$1::uuid`,deployID,status);if e!=nil{writeAgentErr(w,500,"database_error","Could not update deployment status");return};_,_=tx.Exec(r.Context(),`INSERT INTO deployment_logs(deployment_id,level,message) VALUES($1::uuid,'info','Agent started task')`,deployID)}
 if e=tx.Commit(r.Context());e!=nil{writeAgentErr(w,500,"database_error","Could not commit task start");return};writeAgentJSON(w,200,map[string]string{"id":id,"status":"running"})
}
func(a agentTaskRoutes)heartbeat(w http.ResponseWriter,r *http.Request,id string){if r.Method!=http.MethodPost{writeAgentErr(w,405,"method_not_allowed","POST required");return};a.update(w,r,id,"heartbeat")}
func(a agentTaskRoutes)result(w http.ResponseWriter,r *http.Request,id string){if r.Method!=http.MethodPost{writeAgentErr(w,405,"method_not_allowed","POST required");return};agentID,ok:=a.agent(w,r);if !ok{return};var in struct{Status string `json:"status"`;Result json.RawMessage `json:"result"`;Error string `json:"error"`};if !decodeAgent(w,r,&in){return};if in.Status!="succeeded"&&in.Status!="failed"{writeAgentErr(w,400,"validation_error","status must be succeeded or failed");return};if len(in.Result)==0{in.Result=[]byte("{}")};var attempts,max int;err:=a.db.QueryRow(r.Context(),`SELECT attempt_count,max_attempts FROM agent_tasks WHERE id=$1::uuid AND agent_id=$2::uuid AND status='running' AND lease_expires_at>NOW()`,id,agentID).Scan(&attempts,&max);if errors.Is(err,pgx.ErrNoRows){writeAgentErr(w,409,"task_not_running","Task is not running");return};if err!=nil{writeAgentErr(w,500,"database_error","Could not read task");return};next:="succeeded";if in.Status=="failed"{if attempts<max{next="queued"}else{next="failed"}};var taskType,deployID string
 _=a.db.QueryRow(r.Context(),`SELECT task_type,COALESCE(payload->>'deployment_id','') FROM agent_tasks WHERE id=$1::uuid`,id).Scan(&taskType,&deployID)
 _,err=a.db.Exec(r.Context(),`UPDATE agent_tasks SET status=$2::varchar,result=$3::jsonb,error=NULLIF($4,''),lease_expires_at=NULL,completed_at=CASE WHEN $2::varchar IN ('succeeded','failed') THEN NOW() ELSE NULL END,updated_at=NOW() WHERE id=$1::uuid`,id,next,string(in.Result),in.Error);if err!=nil{writeAgentErr(w,500,"database_error","Could not save task result");return}
 if strings.HasPrefix(taskType,"deployment.")&&validUUID(deployID){if in.Status=="succeeded"{status:="healthy";if taskType=="deployment.rollback"{status="rolled_back"};var result map[string]any;_=json.Unmarshal(in.Result,&result);image,_:=result["image_ref"].(string);container,_:=result["container_name"].(string);publicURL,_:=result["public_url"].(string);_,err=a.db.Exec(r.Context(),`UPDATE deployments SET status=$2,image_ref=NULLIF($3,''),container_name=NULLIF($4,''),public_url=NULLIF($5,''),error=NULL,finished_at=NOW(),updated_at=NOW() WHERE id=$1::uuid`,deployID,status,image,container,publicURL);if err!=nil{writeAgentErr(w,500,"database_error","Could not update deployment");return};_,_=a.db.Exec(r.Context(),`INSERT INTO deployment_logs(deployment_id,level,message) VALUES($1::uuid,'info','Deployment completed successfully')`,deployID)}else if next=="failed"{_,_=a.db.Exec(r.Context(),`UPDATE deployments SET status='failed',error=$2,finished_at=NOW(),updated_at=NOW() WHERE id=$1::uuid`,deployID,in.Error);_,_=a.db.Exec(r.Context(),`INSERT INTO deployment_logs(deployment_id,level,message) VALUES($1::uuid,'error',$2)`,deployID,in.Error)}}
 writeAgentJSON(w,200,map[string]string{"id":id,"status":next})}

func(a agentTaskRoutes)event(w http.ResponseWriter,r *http.Request,id string){
 if r.Method!=http.MethodPost{writeAgentErr(w,405,"method_not_allowed","POST required");return}
 agentID,ok:=a.agent(w,r);if !ok{return}
 var in struct{Status string `json:"status"`;Level string `json:"level"`;Message string `json:"message"`}
 if !decodeAgent(w,r,&in){return}
 in.Message=strings.TrimSpace(in.Message);if in.Message==""||len(in.Message)>4096{writeAgentErr(w,400,"validation_error","Message is required and limited to 4096 bytes");return}
 if in.Level==""{in.Level="info"};if in.Level!="debug"&&in.Level!="info"&&in.Level!="warn"&&in.Level!="error"{writeAgentErr(w,400,"validation_error","Invalid log level");return}
 if in.Status!=""&&in.Status!="built"&&in.Status!="deploying"&&in.Status!="rolling_back"{writeAgentErr(w,400,"validation_error","Invalid deployment phase");return}
 var taskType,deployID string
 err:=a.db.QueryRow(r.Context(),`SELECT task_type,COALESCE(payload->>'deployment_id','') FROM agent_tasks WHERE id=$1::uuid AND agent_id=$2::uuid AND status='running' AND lease_expires_at>NOW()`,id,agentID).Scan(&taskType,&deployID)
 if errors.Is(err,pgx.ErrNoRows){writeAgentErr(w,409,"task_not_running","Task is not running");return};if err!=nil{writeAgentErr(w,500,"database_error","Could not read task");return}
 if !strings.HasPrefix(taskType,"deployment.")||!validUUID(deployID){writeAgentErr(w,409,"not_deployment_task","Task is not a deployment");return}
 tx,err:=a.db.Begin(r.Context());if err!=nil{writeAgentErr(w,500,"database_error","Could not store event");return};defer tx.Rollback(r.Context())
 if in.Status!=""{if _,err=tx.Exec(r.Context(),`UPDATE deployments SET status=$2,updated_at=NOW() WHERE id=$1::uuid`,deployID,in.Status);err!=nil{writeAgentErr(w,500,"database_error","Could not update deployment phase");return}}
 if _,err=tx.Exec(r.Context(),`INSERT INTO deployment_logs(deployment_id,level,message) VALUES($1::uuid,$2,$3)`,deployID,in.Level,in.Message);err!=nil{writeAgentErr(w,500,"database_error","Could not store deployment log");return}
 if err=tx.Commit(r.Context());err!=nil{writeAgentErr(w,500,"database_error","Could not commit event");return}
 writeAgentJSON(w,202,map[string]string{"status":"accepted"})
}
