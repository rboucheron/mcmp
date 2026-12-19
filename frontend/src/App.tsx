import { useCallback, useEffect, useMemo, useRef, useState } from "react";
import { Activity, AppWindow, ArrowUpRight, Check, ChevronDown, CircleDot, Code2, Copy, Database, ExternalLink, FileCode2, Folder, FolderOpen, Layers3, LoaderCircle, MoreHorizontal, Play, Plus, Search, Server, Settings2, Square, Terminal, Trash2, X } from "lucide-react";
import { ClearProjectLogs, DeleteProject, GetMySQLStatus, GetProjectLogs, GetProjectStatus, GetProjects, OpenInBrowser, OpenInEditor, OpenProjectFolder, SaveProject, SelectDirectory, StartProject, StopProject, ToggleMySQL } from "../wailsjs/go/main/App";
import { EventsOff, EventsOn } from "../wailsjs/runtime/runtime";
import type { LogLine, ProcessStatus, Project, ProjectType } from "./types";

const empty: Project = { id:"", name:"", type:"php", path:"", entry_dir:"public", port:8080, command:"", auto_start:false };
const initialStatus: ProcessStatus = { state:"stopped", error:"", pid:0, startedAt:0 };
const apiReady = typeof window !== "undefined" && !!(window as any).go;

function App() {
  const [projects,setProjects]=useState<Project[]>([]);
  const [statuses,setStatuses]=useState<Record<string,ProcessStatus>>({});
  const [mysql,setMysql]=useState("stopped");
  const [filter,setFilter]=useState<"all"|"php"|"runtime">("all");
  const [query,setQuery]=useState("");
  const [selected,setSelected]=useState("");
  const [logs,setLogs]=useState<LogLine[]>([]);
  const [modal,setModal]=useState(false);
  const [draft,setDraft]=useState<Project>(empty);
  const [busy,setBusy]=useState("");
  const [error,setError]=useState("");
  const [logOpen,setLogOpen]=useState(true);
  const logEnd=useRef<HTMLDivElement>(null);

  const refresh=useCallback(async()=>{
    try {
      const [items,m]=await Promise.all([GetProjects(),GetMySQLStatus()]);
      setProjects(items||[]); setMysql(m||"stopped");
      const next:Record<string,ProcessStatus>={};
      await Promise.all((items||[]).map(async p=>{ next[p.id]=await GetProjectStatus(p.id)||initialStatus; }));
      setStatuses(next);
      setSelected(current=>current && items.some(p=>p.id===current)?current:(items[0]?.id||""));
    } catch(e) { setError(String(e)); }
  },[]);
  useEffect(()=>{ if(!apiReady)return; void refresh(); const timer=window.setInterval(()=>void refresh(),2500); return()=>window.clearInterval(timer); },[refresh]);
  useEffect(()=>{
    if(!apiReady)return;
    const offLog=EventsOn("project:log",(line:LogLine)=>{ if(line.source===selected) setLogs(old=>[...old,line].slice(-500)); });
    const offState=EventsOn("project:state",()=>void refresh());
    return()=>{ EventsOff("project:log"); EventsOff("project:state"); void offLog; void offState; };
  },[selected,refresh]);
  useEffect(()=>{ if(!selected||!apiReady){setLogs([]);return;} void GetProjectLogs(selected).then(setLogs).catch(e=>setError(String(e))); },[selected]);
  useEffect(()=>{logEnd.current?.scrollIntoView({behavior:"smooth"});},[logs,logOpen]);
  const filtered=useMemo(()=>projects.filter(p=>(filter==="all"||(filter==="php"?p.type==="php":p.type!=="php"))&&(!query||p.name.toLowerCase().includes(query.toLowerCase())||p.path.toLowerCase().includes(query.toLowerCase()))),[projects,filter,query]);
  const active=projects.find(p=>p.id===selected);
  const running=Object.values(statuses).filter(s=>s.state==="running"||s.state==="starting").length;
  const mutate=async(id:string,action:()=>Promise<any>)=>{setBusy(id);setError("");try{await action();await refresh();}catch(e){setError(String(e));}finally{setBusy("");}};
  const openNew=()=>{setDraft(empty);setError("");setModal(true);};
  const edit=(p:Project)=>{setDraft({...p});setError("");setModal(true);};
  const save=async(e:React.FormEvent)=>{e.preventDefault();setBusy("save");setError("");try{const p=await SaveProject(draft);setProjects(old=>{const i=old.findIndex(x=>x.id===p.id);return i<0?[...old,p]:old.map(x=>x.id===p.id?p:x)});setSelected(p.id);setModal(false);await refresh();}catch(err){setError(String(err));}finally{setBusy("");}};
  const chooseFolder=async()=>{try{const path=await SelectDirectory();if(path)setDraft(d=>({...d,path}));}catch(e){setError(String(e));}};
  const toggleType=(type:ProjectType)=>setDraft(d=>({...d,type,entry_dir:type==="php"?(d.entry_dir||"public"):""}));
  const copyLogs=async()=>{try{await navigator.clipboard.writeText(logs.map(l=>l.text).join("\n"));}catch(e){setError(String(e));}};
  const clearLogs=async()=>{if(selected){await ClearProjectLogs(selected);setLogs([]);}};
  const remove=async(p:Project)=>{if(!window.confirm(`Delete "${p.name}" from LocalDev Manager?`))return;await mutate(p.id,()=>DeleteProject(p.id));if(selected===p.id){setSelected("");setLogs([]);}};
  const openURL=(p:Project)=>void mutate(p.id,()=>OpenInBrowser(`http://localhost:${p.port}`));
  const statusLabel=(s?:ProcessStatus)=>s?.state==="running"?"Running":s?.state==="starting"?"Starting":"Stopped";

  return <div className="app-shell">
    <aside className="sidebar">
      <div className="brand"><div className="brand-mark"><Layers3 size={19}/></div><div><strong>localdev</strong><span>MANAGER</span></div></div>
      <div className="workspace-label">WORKSPACE</div>
      <div className="nav-item active"><AppWindow size={17}/> Projects <span className="nav-count">{projects.length}</span></div>
      <div className="sidebar-bottom">
        <div className="sidebar-card"><div className="sidebar-card-icon"><Activity size={17}/></div><div><b>{running} active</b><span>Local processes</span></div><span className="live-dot"/></div>
        <div className="profile"><div className="avatar">LD</div><div><b>Local workspace</b><span>On this Mac</span></div><MoreHorizontal size={18}/></div>
      </div>
    </aside>
    <main className="main">
      <header className="topbar"><div className="breadcrumbs"><span>Workspace</span><span className="crumb-slash">/</span><b>Projects</b></div><div className="top-actions">
        <div className="mysql-control"><div className="mysql-icon"><Database size={16}/></div><div className="mysql-copy"><b>MySQL</b><span>{mysql==="running"?"Service running":mysql==="not_installed"?"Not installed":"Service stopped"}</span></div><button className={`toggle ${mysql==="running"?"on":""}`} disabled={mysql==="not_installed"||busy==="mysql"} onClick={()=>void mutate("mysql",()=>ToggleMySQL(mysql!=="running").then(()=>GetMySQLStatus().then(setMysql)))} aria-label="Toggle MySQL"><i/></button></div>
        <button className="button-primary" onClick={openNew}><Plus size={17}/> New project</button>
      </div></header>
      <section className="content">
        <div className="page-heading"><div><div className="eyebrow">DEVELOPMENT ENVIRONMENT</div><h1>Your projects<span className="heading-period">.</span></h1><p>Manage local servers from one place.</p></div><div className="heading-stat"><span className="stat-number">{projects.length.toString().padStart(2,"0")}</span><span>PROJECTS</span></div></div>
        {error&&<div className="error-banner"><CircleDot size={16}/><span>{error}</span><button onClick={()=>setError("")}><X size={15}/></button></div>}
        <div className="toolbar"><div className="filters">
          {([["all","All projects"],["php","PHP"],["runtime","Node / Bun"]] as const).map(([v,label])=><button key={v} className={filter===v?"filter active":"filter"} onClick={()=>setFilter(v)}>{label}{v==="all"&&<span>{projects.length}</span>}</button>)}
        </div><label className="search"><Search size={16}/><input value={query} onChange={e=>setQuery(e.target.value)} placeholder="Search projects..."/><kbd>⌘ K</kbd></label></div>
        {filtered.length===0?<div className="empty-state"><div className="empty-icon"><FolderOpen size={25}/></div><h3>{projects.length?"No matching projects":"Your workspace is empty"}</h3><p>{projects.length?"Try another filter or search term.":"Add a local project to start managing your development servers."}</p><button className="button-primary" onClick={openNew}><Plus size={16}/> Add your first project</button></div>:
        <div className="project-grid">{filtered.map(p=>{const s=statuses[p.id]||initialStatus;const selectedProject=selected===p.id;return <article key={p.id} className={`project-card ${selectedProject?"selected":""}`} onClick={()=>setSelected(p.id)}>
          <div className="card-top"><div className={`project-icon ${p.type}`}>{p.type==="php"?<FileCode2 size={20}/>:<Code2 size={20}/>}</div><div className="card-badges"><span className={`type-badge ${p.type}`}>{p.type==="php"?"PHP":p.type==="bun"?"BUN":"NODE"}</span><span className={`status-badge ${s.state}`}><i/>{statusLabel(s)}</span></div><button className="icon-button card-more" title="Edit project" onClick={e=>{e.stopPropagation();edit(p)}}><Settings2 size={17}/></button></div>
          <div className="card-title-row"><h3>{p.name}</h3><span className="port">{p.port}</span></div><div className="project-path"><Folder size={14}/><span title={p.path}>{p.path}</span></div>
          <div className="card-footer"><div className="url-link" onClick={e=>{e.stopPropagation();if(s.state==="running")openURL(p)}}><span className={s.state==="running"?"url-dot live":"url-dot"}/><span>localhost:{p.port}</span>{s.state==="running"&&<ArrowUpRight size={13}/>}</div><div className="card-actions">
            <button className={s.state==="running"||s.state==="starting"?"button-stop":"button-start"} disabled={busy===p.id||s.state==="starting"} onClick={e=>{e.stopPropagation();void mutate(p.id,()=>s.state==="running"?StopProject(p.id):StartProject(p.id))}}>{busy===p.id?<LoaderCircle className="spin" size={14}/>:s.state==="running"?<Square size={13} fill="currentColor"/>:<Play size={14} fill="currentColor"/>}{s.state==="running"?"Stop":s.state==="starting"?"Starting":"Start"}</button>
            <button className="icon-button" title="Open project folder" onClick={e=>{e.stopPropagation();void OpenProjectFolder(p.path)}}><FolderOpen size={16}/></button><button className="icon-button" title="Open in Visual Studio Code" onClick={e=>{e.stopPropagation();void OpenInEditor(p.path)}}><Code2 size={16}/></button>
            <button className="icon-button" title="Delete project" onClick={e=>{e.stopPropagation();void remove(p)}}><Trash2 size={16}/></button>
          </div></div>
        </article>})}</div>}
        <div className="section-foot"><span><span className="live-dot"/> All services run locally on your Mac</span><span>LOCALDEV MANAGER <b>·</b> MVP</span></div>
      </section>
      <section className={`logs-panel ${logOpen?"":"collapsed"}`}>
        <div className="logs-header"><button className="logs-heading" onClick={()=>setLogOpen(v=>!v)}><Terminal size={16}/><b>Console</b><span className="console-divider"/><span className="console-name">{active?.name||"Select a project"}</span><ChevronDown className={logOpen?"chevron-open":""} size={15}/></button><div className="logs-tools"><span className="log-count">{logs.length} lines</span><button onClick={()=>void clearLogs()} disabled={!selected}><X size={14}/> Clear</button><button onClick={()=>void copyLogs()} disabled={!logs.length}><Copy size={14}/> Copy</button></div></div>
        {logOpen&&<div className="logs-body"><div className="logs-lines">{logs.length?logs.map((line,i)=><div className={`log-line ${line.stream}`} key={`${line.time}-${i}`}><time>{new Date(line.time).toLocaleTimeString("en-GB",{hour12:false})}</time><span className="log-stream">{line.stream==="stderr"?"ERR":line.stream==="system"?"SYS":"OUT"}</span><code>{line.text}</code></div>):<div className="logs-empty"><span className="terminal-prompt">›</span> {active?"No output yet. Start this project to see its logs.":"Select a project to inspect its output."}</div>}<div ref={logEnd}/></div><div className="logs-status"><span><i/> LIVE OUTPUT</span><span>STDOUT / STDERR</span></div></div>}
      </section>
    </main>
    {modal&&<div className="modal-backdrop" onMouseDown={e=>{if(e.target===e.currentTarget)setModal(false)}}><form className="project-modal" onSubmit={save}>
      <div className="modal-header"><div><div className="eyebrow">{draft.id?"PROJECT SETTINGS":"NEW WORKSPACE"}</div><h2>{draft.id?"Edit project":"Add a project"}</h2></div><button type="button" className="icon-button" onClick={()=>setModal(false)}><X size={19}/></button></div>
      <label className="field-label">Project name<input required value={draft.name} onChange={e=>setDraft(d=>({...d,name:e.target.value}))} placeholder="e.g. Foliode API"/></label>
      <label className="field-label">Project folder<div className="path-picker"><input required value={draft.path} onChange={e=>setDraft(d=>({...d,path:e.target.value}))} placeholder="/Users/you/dev/project"/><button type="button" onClick={()=>void chooseFolder()}><FolderOpen size={16}/> Browse</button></div></label>
      <div className="field-row"><label className="field-label">Runtime<select value={draft.type} onChange={e=>toggleType(e.target.value as ProjectType)}><option value="php">PHP</option><option value="node">Node.js</option><option value="bun">Bun</option></select></label><label className="field-label">Port<input required type="number" min="1" max="65535" value={draft.port} onChange={e=>setDraft(d=>({...d,port:Number(e.target.value)}))}/></label></div>
      {draft.type==="php"?<label className="field-label">Document root<input value={draft.entry_dir} onChange={e=>setDraft(d=>({...d,entry_dir:e.target.value}))} placeholder="public"/></label>:<label className="field-label">Start command<input required value={draft.command} onChange={e=>setDraft(d=>({...d,command:e.target.value}))} placeholder={draft.type==="bun"?"bun run dev":"npm run dev"}/></label>}
      <label className="checkbox-field"><input type="checkbox" checked={draft.auto_start} onChange={e=>setDraft(d=>({...d,auto_start:e.target.checked}))}/><span><b>Start automatically</b><small>Launch this server when LocalDev Manager opens.</small></span></label>
      <div className="modal-footer"><button type="button" className="button-secondary" onClick={()=>setModal(false)}>Cancel</button><button className="button-primary" disabled={busy==="save"}>{busy==="save"?<LoaderCircle className="spin" size={15}/>:<Check size={16}/>} Save project</button></div>
    </form></div>}
  </div>;
}
export default App;
