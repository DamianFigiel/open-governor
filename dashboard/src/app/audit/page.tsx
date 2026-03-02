"use client";

import { useCallback, useEffect, useState } from "react";
import { Search, Shield, RefreshCw, ChevronDown, ChevronRight } from "lucide-react";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Badge } from "@/components/ui/badge";
import {
  Card,
  CardContent,
  CardHeader,
  CardTitle,
} from "@/components/ui/card";
import { getAuditEventsFromService, getAgents, getTeams, getProjects, type AuditEventData, type AgentData, type TeamData, type ProjectData } from "@/lib/api";

function getDecisionBadge(decision: string) {
  if (!decision) return <Badge variant="secondary">unknown</Badge>;
  if (decision === "allow") return <Badge variant="success">Allow</Badge>;
  if (decision === "flag") return <Badge variant="warning">Flag</Badge>;
  if (decision.startsWith("policy_denied") || decision.startsWith("kill_switch") || decision === "deny")
    return <Badge variant="destructive">Blocked</Badge>;
  return <Badge variant="secondary">{decision}</Badge>;
}

export default function AuditPage() {
  const [events, setEvents] = useState<AuditEventData[]>([]);
  const [loading, setLoading] = useState(true);
  const [search, setSearch] = useState("");
  const [expandedRow, setExpandedRow] = useState<string | null>(null);
  const [agents, setAgents] = useState<AgentData[]>([]);
  const [teams, setTeams] = useState<TeamData[]>([]);
  const [projectsList, setProjectsList] = useState<ProjectData[]>([]);
  const [filterTeam, setFilterTeam] = useState("");
  const [filterProject, setFilterProject] = useState("");

  const fetchEvents = useCallback(async () => {
    try {
      const [data, agentsData, teamsData, projectsData] = await Promise.all([
        getAuditEventsFromService(),
        getAgents(),
        getTeams(),
        getProjects(),
      ]);
      const sorted = (data.events || []).sort((a, b) =>
        new Date(b.timestamp).getTime() - new Date(a.timestamp).getTime()
      );
      setEvents(sorted);
      setAgents(agentsData.agents || []);
      setTeams(teamsData.teams || []);
      setProjectsList(projectsData.projects || []);
    } catch {
      // silent
    } finally {
      setLoading(false);
    }
  }, []);

  useEffect(() => {
    fetchEvents();
    const interval = setInterval(fetchEvents, 5000);
    return () => clearInterval(interval);
  }, [fetchEvents]);

  const agentMap = new Map(agents.map((a) => [a.id, a]));

  const filtered = events.filter((e) => {
    const matchesSearch =
      !search ||
      (e.agent_id || "").toLowerCase().includes(search.toLowerCase()) ||
      (e.event_type || "").toLowerCase().includes(search.toLowerCase()) ||
      (e.correlation_id || "").toLowerCase().includes(search.toLowerCase()) ||
      (e.action || "").toLowerCase().includes(search.toLowerCase()) ||
      (e.resource || "").toLowerCase().includes(search.toLowerCase());

    if (!matchesSearch) return false;

    if (filterTeam || filterProject) {
      const agent = agentMap.get(e.agent_id);
      if (!agent) return false;
      if (filterTeam && agent.team_id !== filterTeam) return false;
      if (filterProject && agent.project_id !== filterProject) return false;
    }

    return true;
  });

  return (
    <div className="p-8 space-y-8">
      <div className="flex items-center justify-between">
        <div>
          <h1 className="text-3xl font-bold tracking-tight">Audit</h1>
          <p className="text-muted-foreground mt-1">
            Review the governance audit trail.
          </p>
        </div>
        <Button variant="ghost" size="sm" onClick={fetchEvents}>
          <RefreshCw className="h-4 w-4" />
        </Button>
      </div>

      <div className="flex gap-4 items-center">
        <select
          className="flex h-10 rounded-md border border-input bg-background px-3 py-2 text-sm ring-offset-background focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring"
          value={filterTeam}
          onChange={(e) => setFilterTeam(e.target.value)}
        >
          <option value="">All Teams</option>
          {teams.map((t) => (
            <option key={t.id} value={t.id}>{t.name}</option>
          ))}
        </select>
        <select
          className="flex h-10 rounded-md border border-input bg-background px-3 py-2 text-sm ring-offset-background focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring"
          value={filterProject}
          onChange={(e) => setFilterProject(e.target.value)}
        >
          <option value="">All Projects</option>
          {projectsList.map((p) => (
            <option key={p.id} value={p.id}>{p.name}</option>
          ))}
        </select>
      </div>

      <Card>
        <CardHeader>
          <div className="flex items-center justify-between">
            <CardTitle className="text-lg">
              Audit Events
              {events.length > 0 && (
                <span className="ml-2 text-sm font-normal text-muted-foreground">
                  ({events.length} event{events.length !== 1 ? "s" : ""})
                </span>
              )}
            </CardTitle>
            <div className="relative w-72">
              <Search className="absolute left-3 top-1/2 h-4 w-4 -translate-y-1/2 text-muted-foreground" />
              <Input
                placeholder="Search events..."
                value={search}
                onChange={(e) => setSearch(e.target.value)}
                className="pl-9"
              />
            </div>
          </div>
        </CardHeader>
        <CardContent>
          {loading ? (
            <div className="flex items-center justify-center py-16 text-muted-foreground">
              Loading...
            </div>
          ) : filtered.length === 0 ? (
            <div className="flex flex-col items-center justify-center py-16 text-center">
              <Shield className="h-12 w-12 text-muted-foreground/50 mb-4" />
              <h3 className="text-lg font-medium">No audit events recorded yet.</h3>
              <p className="text-muted-foreground text-sm mt-1">
                Events will appear here as agents interact with the governance layer.
              </p>
            </div>
          ) : (
            <div className="overflow-x-auto">
              <table className="w-full text-sm">
                <thead>
                  <tr className="border-b border-border">
                    <th className="py-3 px-4 text-left font-medium text-muted-foreground w-8"></th>
                    <th className="py-3 px-4 text-left font-medium text-muted-foreground">Timestamp</th>
                    <th className="py-3 px-4 text-left font-medium text-muted-foreground">Agent</th>
                    <th className="py-3 px-4 text-left font-medium text-muted-foreground">Event Type</th>
                    <th className="py-3 px-4 text-left font-medium text-muted-foreground">Action</th>
                    <th className="py-3 px-4 text-left font-medium text-muted-foreground">Resource</th>
                    <th className="py-3 px-4 text-left font-medium text-muted-foreground">Decision</th>
                  </tr>
                </thead>
                <tbody>
                  {filtered.map((event) => (
                    <>
                      <tr
                        key={event.event_id}
                        className="border-b border-border last:border-0 cursor-pointer hover:bg-muted/50 transition-colors"
                        onClick={() => setExpandedRow(expandedRow === event.event_id ? null : event.event_id)}
                      >
                        <td className="py-3 px-4">
                          {expandedRow === event.event_id
                            ? <ChevronDown className="h-4 w-4 text-muted-foreground" />
                            : <ChevronRight className="h-4 w-4 text-muted-foreground" />}
                        </td>
                        <td className="py-3 px-4 font-mono text-xs">
                          {new Date(event.timestamp).toLocaleString()}
                        </td>
                        <td className="py-3 px-4 font-mono text-xs">{event.agent_id?.slice(0, 8)}...</td>
                        <td className="py-3 px-4">{event.event_type}</td>
                        <td className="py-3 px-4">{event.action}</td>
                        <td className="py-3 px-4">{event.resource}</td>
                        <td className="py-3 px-4">{getDecisionBadge(event.decision)}</td>
                      </tr>
                      {expandedRow === event.event_id && (
                        <tr key={`${event.event_id}-detail`} className="border-b border-border bg-muted/30">
                          <td colSpan={7} className="px-8 py-4">
                            <div className="grid grid-cols-2 md:grid-cols-3 gap-4 text-xs">
                              <div>
                                <span className="text-muted-foreground block mb-1">Event ID</span>
                                <span className="font-mono">{event.event_id}</span>
                              </div>
                              <div>
                                <span className="text-muted-foreground block mb-1">Agent ID</span>
                                <span className="font-mono">{event.agent_id}</span>
                              </div>
                              <div>
                                <span className="text-muted-foreground block mb-1">Event Type</span>
                                <span className="font-medium">{event.event_type}</span>
                              </div>
                              <div>
                                <span className="text-muted-foreground block mb-1">Action (Model)</span>
                                <span className="font-medium">{event.action}</span>
                              </div>
                              <div>
                                <span className="text-muted-foreground block mb-1">Resource (Provider)</span>
                                <span className="font-medium">{event.resource}</span>
                              </div>
                              <div>
                                <span className="text-muted-foreground block mb-1">Decision</span>
                                {getDecisionBadge(event.decision)}
                              </div>
                              {event.decision && event.decision !== "allow" && (
                                <div className="col-span-full">
                                  <span className="text-muted-foreground block mb-1">Violation Details</span>
                                  <span className="font-mono text-red-400">{event.decision}</span>
                                </div>
                              )}
                              <div>
                                <span className="text-muted-foreground block mb-1">Correlation ID</span>
                                <span className="font-mono">{event.correlation_id}</span>
                              </div>
                              <div>
                                <span className="text-muted-foreground block mb-1">Timestamp</span>
                                <span className="font-mono">{new Date(event.timestamp).toISOString()}</span>
                              </div>
                              {event.prompt_hash && (
                                <div>
                                  <span className="text-muted-foreground block mb-1">Prompt Hash</span>
                                  <span className="font-mono">{event.prompt_hash}</span>
                                </div>
                              )}
                              {event.response_hash && (
                                <div>
                                  <span className="text-muted-foreground block mb-1">Response Hash</span>
                                  <span className="font-mono">{event.response_hash}</span>
                                </div>
                              )}
                              {event.reasoning_chain && (
                                <div className="col-span-full">
                                  <span className="text-muted-foreground block mb-1">Reasoning Chain</span>
                                  <span className="font-mono">{event.reasoning_chain}</span>
                                </div>
                              )}
                              {event.prompt_text && (
                                <div className="col-span-full">
                                  <span className="text-muted-foreground block mb-1">Prompt</span>
                                  <pre className="font-mono text-xs bg-background rounded-md p-3 overflow-x-auto max-h-48 whitespace-pre-wrap break-all">{event.prompt_text}</pre>
                                </div>
                              )}
                              {event.response_text && (
                                <div className="col-span-full">
                                  <span className="text-muted-foreground block mb-1">Response</span>
                                  <pre className="font-mono text-xs bg-background rounded-md p-3 overflow-x-auto max-h-48 whitespace-pre-wrap break-all">{event.response_text}</pre>
                                </div>
                              )}
                            </div>
                          </td>
                        </tr>
                      )}
                    </>
                  ))}
                </tbody>
              </table>
            </div>
          )}
        </CardContent>
      </Card>
    </div>
  );
}
