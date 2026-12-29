export interface SearchResult {
  entity_type: string;
  entity_id: number;
  project_id?: number; // hanya untuk hasil task
  title: string;
  snippet: string;
}

export interface SearchResponse {
  projects: SearchResult[];
  tasks: SearchResult[];
  requests: SearchResult[];
}