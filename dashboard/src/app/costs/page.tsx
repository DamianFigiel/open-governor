"use client";

import { useCallback, useEffect, useState } from "react";
import { DollarSign, TrendingUp, Zap, RefreshCw, ChevronDown, ChevronRight } from "lucide-react";
import { Button } from "@/components/ui/button";
import { Badge } from "@/components/ui/badge";
import {
  Card,
  CardContent,
  CardHeader,
  CardTitle,
} from "@/components/ui/card";
import {
  BarChart,
  Bar,
  XAxis,
  YAxis,
  CartesianGrid,
  Tooltip,
  ResponsiveContainer,
} from "recharts";
import { getCostSummary, getAgentRequests, getTeams, getProjects, type AgentRequestData, type TeamData, type ProjectData } from "@/lib/api";

interface CostSummary {
  total_cost: number;
  total_tokens: number;
  request_count: number;
  by_agent: { agent_id: string; provider: string; model: string; total_cost: number; total_tokens: number; request_count: number }[];
}

export default function CostsPage() {
  const [summary, setSummary] = useState<CostSummary | null>(null);
  const [requests, setRequests] = useState<AgentRequestData[]>([]);
  const [loading, setLoading] = useState(true);
  const [expandedRow, setExpandedRow] = useState<string | null>(null);
  const [teams, setTeams] = useState<TeamData[]>([]);
  const [projectsList, setProjectsList] = useState<ProjectData[]>([]);
  const [filterTeam, setFilterTeam] = useState("");
  const [filterProject, setFilterProject] = useState("");

  const fetchData = useCallback(async () => {
    try {
      const [costData, reqData, teamsData, projectsData] = await Promise.all([
        getCostSummary() as Promise<CostSummary>,
        getAgentRequests(),
        getTeams(),
        getProjects(),
      ]);
      setSummary(costData);
      const sortedReqs = (reqData.requests || []).sort((a: AgentRequestData, b: AgentRequestData) =>
        new Date(b.timestamp).getTime() - new Date(a.timestamp).getTime()
      );
      setRequests(sortedReqs);
      setTeams(teamsData.teams || []);
      setProjectsList(projectsData.projects || []);
    } catch {
      // silent
    } finally {
      setLoading(false);
    }
  }, []);

  useEffect(() => {
    fetchData();
    const interval = setInterval(fetchData, 5000);
    return () => clearInterval(interval);
  }, [fetchData]);

  const filteredRequests = requests.filter(
    (r) => (!filterTeam || r.team_id === filterTeam) && (!filterProject || r.project_id === filterProject)
  );

  const totalCost = summary?.total_cost ?? 0;
  const totalTokens = summary?.total_tokens ?? 0;
  const requestCount = summary?.request_count ?? 0;

  const chartData = (summary?.by_agent || []).map((a) => ({
    agent: a.agent_id?.slice(0, 8) + "...",
    cost: Number(a.total_cost) || 0,
    tokens: Number(a.total_tokens) || 0,
  }));

  const summaryCards = [
    {
      title: "Total Cost",
      value: `$${Number(totalCost).toFixed(4)}`,
      description: `${requestCount} requests`,
      icon: DollarSign,
    },
    {
      title: "Total Tokens",
      value: loading ? "..." : Number(totalTokens).toLocaleString(),
      description: "Across all agents",
      icon: TrendingUp,
    },
    {
      title: "Avg Cost / Request",
      value: requestCount > 0 ? `$${(Number(totalCost) / Number(requestCount)).toFixed(6)}` : "$0.00",
      description: "Per request",
      icon: Zap,
    },
  ];

  return (
    <div className="p-8 space-y-8">
      <div className="flex items-center justify-between">
        <div>
          <h1 className="text-3xl font-bold tracking-tight">Costs</h1>
          <p className="text-muted-foreground mt-1">
            Monitor and control AI agent spending.
          </p>
        </div>
        <Button variant="ghost" size="sm" onClick={fetchData}>
          <RefreshCw className="h-4 w-4" />
        </Button>
      </div>

      <div className="grid gap-4 md:grid-cols-3">
        {summaryCards.map((card) => (
          <Card key={card.title}>
            <CardHeader className="flex flex-row items-center justify-between space-y-0 pb-2">
              <CardTitle className="text-sm font-medium">
                {card.title}
              </CardTitle>
              <card.icon className="h-4 w-4 text-muted-foreground" />
            </CardHeader>
            <CardContent>
              <div className="text-2xl font-bold">{card.value}</div>
              <p className="text-xs text-muted-foreground">
                {card.description}
              </p>
            </CardContent>
          </Card>
        ))}
      </div>

      {chartData.length > 0 && (
        <Card>
          <CardHeader>
            <CardTitle className="text-lg">Cost by Agent</CardTitle>
          </CardHeader>
          <CardContent>
            <div className="h-[300px]">
              <ResponsiveContainer width="100%" height="100%">
                <BarChart data={chartData}>
                  <CartesianGrid strokeDasharray="3 3" stroke="#e2e8f044" />
                  <XAxis dataKey="agent" stroke="#94a3b8" fontSize={12} tickLine={false} axisLine={false} />
                  <YAxis stroke="#94a3b8" fontSize={12} tickLine={false} axisLine={false} tickFormatter={(value) => `$${value}`} />
                  <Tooltip
                    contentStyle={{ backgroundColor: "var(--card)", border: "1px solid var(--border)", borderRadius: "8px", color: "var(--foreground)" }}
                    formatter={(value) => [`$${Number(value ?? 0).toFixed(6)}`, "Cost"]}
                  />
                  <Bar dataKey="cost" fill="#3b82f6" radius={[4, 4, 0, 0]} />
                </BarChart>
              </ResponsiveContainer>
            </div>
          </CardContent>
        </Card>
      )}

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
          <CardTitle className="text-lg">
            Recent Requests
            {filteredRequests.length > 0 && (
              <span className="ml-2 text-sm font-normal text-muted-foreground">
                ({filteredRequests.length})
              </span>
            )}
          </CardTitle>
        </CardHeader>
        <CardContent>
          {filteredRequests.length === 0 ? (
            <div className="flex items-center justify-center py-16 text-muted-foreground">
              No requests recorded yet. Cost data will appear once agents make LLM calls.
            </div>
          ) : (
            <div className="overflow-x-auto">
              <table className="w-full text-sm">
                <thead>
                  <tr className="border-b border-border">
                    <th className="py-3 px-4 text-left font-medium text-muted-foreground w-8"></th>
                    <th className="py-3 px-4 text-left font-medium text-muted-foreground">Time</th>
                    <th className="py-3 px-4 text-left font-medium text-muted-foreground">Agent</th>
                    <th className="py-3 px-4 text-left font-medium text-muted-foreground">Provider</th>
                    <th className="py-3 px-4 text-left font-medium text-muted-foreground">Tokens</th>
                    <th className="py-3 px-4 text-left font-medium text-muted-foreground">Cost</th>
                    <th className="py-3 px-4 text-left font-medium text-muted-foreground">Latency</th>
                    <th className="py-3 px-4 text-left font-medium text-muted-foreground">Decision</th>
                  </tr>
                </thead>
                <tbody>
                  {filteredRequests.slice(0, 50).map((req) => (
                    <>
                      <tr
                        key={req.request_id}
                        className="border-b border-border last:border-0 cursor-pointer hover:bg-muted/50 transition-colors"
                        onClick={() => setExpandedRow(expandedRow === req.request_id ? null : req.request_id)}
                      >
                        <td className="py-3 px-4">
                          {expandedRow === req.request_id
                            ? <ChevronDown className="h-4 w-4 text-muted-foreground" />
                            : <ChevronRight className="h-4 w-4 text-muted-foreground" />}
                        </td>
                        <td className="py-3 px-4 font-mono text-xs">
                          {new Date(req.timestamp).toLocaleTimeString()}
                        </td>
                        <td className="py-3 px-4 font-mono text-xs">{req.agent_id?.slice(0, 8)}...</td>
                        <td className="py-3 px-4 text-xs">{req.provider}/{req.model}</td>
                        <td className="py-3 px-4 text-xs">{Number(req.total_tokens).toLocaleString()}</td>
                        <td className="py-3 px-4 text-xs font-medium">${Number(req.cost_usd).toFixed(6)}</td>
                        <td className="py-3 px-4 text-xs">{req.latency_ms}ms</td>
                        <td className="py-3 px-4">
                          <Badge variant={req.policy_decision === "allow" ? "success" : "destructive"}>
                            {req.policy_decision}
                          </Badge>
                        </td>
                      </tr>
                      {expandedRow === req.request_id && (
                        <tr key={`${req.request_id}-detail`} className="border-b border-border bg-muted/30">
                          <td colSpan={8} className="px-8 py-4">
                            <div className="grid grid-cols-2 md:grid-cols-4 gap-4 text-xs">
                              <div>
                                <span className="text-muted-foreground block mb-1">Request ID</span>
                                <span className="font-mono">{req.request_id}</span>
                              </div>
                              <div>
                                <span className="text-muted-foreground block mb-1">Agent ID</span>
                                <span className="font-mono">{req.agent_id}</span>
                              </div>
                              <div>
                                <span className="text-muted-foreground block mb-1">Team ID</span>
                                <span className="font-mono">{req.team_id || "N/A"}</span>
                              </div>
                              <div>
                                <span className="text-muted-foreground block mb-1">Project ID</span>
                                <span className="font-mono">{req.project_id || "N/A"}</span>
                              </div>
                              <div>
                                <span className="text-muted-foreground block mb-1">Prompt Tokens</span>
                                <span className="font-medium">{Number(req.prompt_tokens).toLocaleString()}</span>
                              </div>
                              <div>
                                <span className="text-muted-foreground block mb-1">Completion Tokens</span>
                                <span className="font-medium">{Number(req.completion_tokens).toLocaleString()}</span>
                              </div>
                              <div>
                                <span className="text-muted-foreground block mb-1">Total Tokens</span>
                                <span className="font-medium">{Number(req.total_tokens).toLocaleString()}</span>
                              </div>
                              <div>
                                <span className="text-muted-foreground block mb-1">Timestamp</span>
                                <span className="font-mono">{new Date(req.timestamp).toISOString()}</span>
                              </div>
                              <div>
                                <span className="text-muted-foreground block mb-1">Latency</span>
                                <span className="font-medium">{req.latency_ms}ms</span>
                              </div>
                              <div>
                                <span className="text-muted-foreground block mb-1">Cost</span>
                                <span className="font-medium">${Number(req.cost_usd).toFixed(6)}</span>
                              </div>
                              <div>
                                <span className="text-muted-foreground block mb-1">Status</span>
                                <span className="font-medium">{req.status}</span>
                              </div>
                              <div>
                                <span className="text-muted-foreground block mb-1">Policy Decision</span>
                                <Badge variant={req.policy_decision === "allow" ? "success" : "destructive"}>
                                  {req.policy_decision}
                                </Badge>
                              </div>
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
