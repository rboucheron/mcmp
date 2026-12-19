export type ProjectType = "php" | "node" | "bun";
export interface Project {
  id: string; name: string; type: ProjectType; path: string;
  entry_dir: string; port: number; command: string; auto_start: boolean;
}
export interface ProcessStatus { state: "stopped" | "starting" | "running"; error: string; pid: number; startedAt: number; }
export interface LogLine { source: string; stream: "stdout" | "stderr" | "system"; text: string; time: number; }
