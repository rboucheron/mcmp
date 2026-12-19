import {
  ClearProjectLogs,
  DeleteProject,
  GetMySQLStatus,
  GetProjectLogs as getProjectLogs,
  GetProjectStatus as getProjectStatus,
  GetProjects as getProjects,
  OpenInBrowser,
  OpenInEditor,
  OpenProjectFolder,
  SaveProject as saveProject,
  SelectDirectory,
  StartProject,
  StopProject,
  ToggleMySQL,
} from "../wailsjs/go/main/App";
import type { LogLine, ProcessStatus, Project, ProjectType } from "./types";

type WireObject = Record<string, unknown>;

function object(value: unknown, label: string): WireObject {
  if (typeof value !== "object" || value === null) {
    throw new TypeError(`Invalid ${label} returned by Wails`);
  }
  return value as WireObject;
}

function projectType(value: unknown): ProjectType {
  if (value === "php" || value === "node" || value === "bun") return value;
  throw new TypeError(`Unsupported project type returned by Wails: ${String(value)}`);
}

function processState(value: unknown): ProcessStatus["state"] {
  if (value === "stopped" || value === "starting" || value === "running") return value;
  throw new TypeError(`Unsupported process state returned by Wails: ${String(value)}`);
}

function logStream(value: unknown): LogLine["stream"] {
  if (value === "stdout" || value === "stderr" || value === "system") return value;
  throw new TypeError(`Unsupported log stream returned by Wails: ${String(value)}`);
}

function toProject(value: unknown): Project {
  const item = object(value, "project");
  if (
    typeof item.id !== "string" ||
    typeof item.name !== "string" ||
    typeof item.path !== "string" ||
    typeof item.entry_dir !== "string" ||
    typeof item.port !== "number" ||
    typeof item.command !== "string" ||
    typeof item.auto_start !== "boolean"
  ) {
    throw new TypeError("Invalid project fields returned by Wails");
  }

  return {
    id: item.id,
    name: item.name,
    type: projectType(item.type),
    path: item.path,
    entry_dir: item.entry_dir,
    port: item.port,
    command: item.command,
    auto_start: item.auto_start,
  };
}

function toProcessStatus(value: unknown): ProcessStatus {
  const item = object(value, "process status");
  if (
    typeof item.error !== "string" ||
    typeof item.pid !== "number" ||
    typeof item.startedAt !== "number"
  ) {
    throw new TypeError("Invalid process status fields returned by Wails");
  }

  return {
    state: processState(item.state),
    error: item.error,
    pid: item.pid,
    startedAt: item.startedAt,
  };
}

function toLogLine(value: unknown): LogLine {
  const item = object(value, "log line");
  if (
    typeof item.source !== "string" ||
    typeof item.text !== "string" ||
    typeof item.time !== "number"
  ) {
    throw new TypeError("Invalid log line fields returned by Wails");
  }

  return {
    source: item.source,
    stream: logStream(item.stream),
    text: item.text,
    time: item.time,
  };
}

export async function GetProjects(): Promise<Project[]> {
  return (await getProjects()).map(toProject);
}

export async function SaveProject(project: Project): Promise<Project> {
  return toProject(await saveProject(project));
}

export async function GetProjectStatus(id: string): Promise<ProcessStatus> {
  return toProcessStatus(await getProjectStatus(id));
}

export async function GetProjectLogs(id: string): Promise<LogLine[]> {
  return (await getProjectLogs(id)).map(toLogLine);
}

export {
  ClearProjectLogs,
  DeleteProject,
  GetMySQLStatus,
  OpenInBrowser,
  OpenInEditor,
  OpenProjectFolder,
  SelectDirectory,
  StartProject,
  StopProject,
  ToggleMySQL,
};
