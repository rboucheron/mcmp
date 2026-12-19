import type { Project, ProcessStatus, LogLine } from "../../../src/types";

export function GetProjects(): Promise<Project[]>;
export function SaveProject(arg1: Project): Promise<Project>;
export function DeleteProject(arg1: string): Promise<void>;
export function SelectDirectory(): Promise<string>;
export function StartProject(arg1: string): Promise<void>;
export function StopProject(arg1: string): Promise<void>;
export function GetProjectStatus(arg1: string): Promise<ProcessStatus>;
export function GetProjectLogs(arg1: string): Promise<LogLine[]>;
export function ClearProjectLogs(arg1: string): Promise<void>;
export function GetMySQLStatus(): Promise<string>;
export function ToggleMySQL(arg1: boolean): Promise<void>;
export function OpenInBrowser(arg1: string): Promise<void>;
export function OpenProjectFolder(arg1: string): Promise<void>;
export function OpenInEditor(arg1: string): Promise<void>;
