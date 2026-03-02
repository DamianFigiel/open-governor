"use client";

import { useCallback, useEffect, useState } from "react";
import {
  Bot,
  DollarSign,
  AlertTriangle,
  ShieldCheck,
} from "lucide-react";
import {
  Card,
  CardContent,
  CardHeader,
  CardTitle,
} from "@/components/ui/card";
import { Badge } from "@/components/ui/badge";
import {
  getAgents,
  getPolicies,
  getCostSummary,
  getAgentRequests,
  type AgentData,
  type PolicyData,
  type AgentRequestData,
} from "@/lib/api";

export default function DashboardPage() {
  const [agents, setAgents] = useState<AgentData[]>([]);
  const [policies, setPolicies] = useState<PolicyData[]>([]);
  const [costData, setCostData] = useState<{ total_cost: number; total_tokens: number; request_count: number }>({ total_cost: 0, total_tokens: 0, request_count: 0 });
  const [requests, setRequests] = useState<AgentRequestData[]>([]);
  const [loading, setLoading] = useState(true);

  const fetchData = useCallback(async () => {
    try {
      const [agentsData, policiesData, costs, reqData] = await Promise.all([
        getAgents(),
        getPolicies(),
        getCostSummary() as Promise<{ total_cost: number; total_tokens: number; request_count: number }>,
        getAgentRequests(),
      ]);
      setAgents(agentsData.agents || []);
      setPolicies(policiesData.policies || []);
      setCostData(costs);
      const sortedReqs = (reqData.requests || []).sort((a: AgentRequestData, b: AgentRequestData) =>
        new Date(b.timestamp).getTime() - new Date(a.timestamp).getTime()
      );
      setRequests(sortedReqs);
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

  const activeAgents = agents.filter((a) => a.status === "active").length;
  const highRiskAgents = agents.filter((a) => a.risk_score > 70).length;
  const enabledPolicies = policies.filter((p) => p.enabled).length;

  const metrics = [
    {
      title: "Total Agents",
      value: loading ? "..." : String(agents.length),
      icon: Bot,
      description: `${activeAgents} active`,
    },
    {
      title: "Total Spend",
      value: `$${Number(costData.total_cost).toFixed(4)}`,
      icon: DollarSign,
      description: `${Number(costData.request_count)} requests, ${Number(costData.total_tokens).toLocaleString()} tokens`,
    },
    {
      title: "High Risk Agents",
      value: loading ? "..." : String(highRiskAgents),
      icon: AlertTriangle,
      description: highRiskAgents > 0 ? "Requires attention" : "All clear",
    },
    {
      title: "Active Policies",
      value: loading ? "..." : String(enabledPolicies),
      icon: ShieldCheck,
      description: `${policies.length} total configured`,
    },
  ];

  return (
    <div className="p-8 space-y-8">
      <div>
        <h1 className="text-3xl font-bold tracking-tight">Dashboard</h1>
        <p className="text-muted-foreground mt-1">
          Overview of your AI agent governance platform.
        </p>
      </div>

      <div className="grid gap-4 md:grid-cols-2 lg:grid-cols-4">
        {metrics.map((metric) => (
          <Card key={metric.title}>
            <CardHeader className="flex flex-row items-center justify-between space-y-0 pb-2">
              <CardTitle className="text-sm font-medium">
                {metric.title}
              </CardTitle>
              <metric.icon className="h-4 w-4 text-muted-foreground" />
            </CardHeader>
            <CardContent>
              <div className="text-2xl font-bold">{metric.value}</div>
              <p className="text-xs text-muted-foreground">
                {metric.description}
              </p>
            </CardContent>
          </Card>
        ))}
      </div>

      {agents.length > 0 && (
        <Card>
          <CardHeader>
            <CardTitle className="text-lg">Registered Agents</CardTitle>
          </CardHeader>
          <CardContent>
            <div className="space-y-2">
              {agents.slice(0, 5).map((agent) => (
                <div key={agent.id} className="flex items-center justify-between py-2 border-b border-border last:border-0">
                  <div>
                    <p className="font-medium text-sm">{agent.name}</p>
                    <p className="text-xs text-muted-foreground">{agent.model_provider}/{agent.model_name}</p>
                  </div>
                  <div className="text-right">
                    <p className="text-sm">{agent.version}</p>
                    <p className="text-xs text-muted-foreground">{agent.status}</p>
                  </div>
                </div>
              ))}
            </div>
          </CardContent>
        </Card>
      )}

      <Card>
        <CardHeader>
          <CardTitle className="text-lg">Recent Activity</CardTitle>
        </CardHeader>
        <CardContent>
          {requests.length === 0 ? (
            <div className="flex items-center justify-center py-12 text-muted-foreground text-sm">
              No activity yet. Run an agent through the Governor to see requests here.
            </div>
          ) : (
            <div className="overflow-x-auto">
              <table className="w-full text-sm">
                <thead>
                  <tr className="border-b border-border">
                    <th className="py-3 px-4 text-left font-medium text-muted-foreground">Time</th>
                    <th className="py-3 px-4 text-left font-medium text-muted-foreground">Agent</th>
                    <th className="py-3 px-4 text-left font-medium text-muted-foreground">Provider</th>
                    <th className="py-3 px-4 text-left font-medium text-muted-foreground">Tokens</th>
                    <th className="py-3 px-4 text-left font-medium text-muted-foreground">Cost</th>
                    <th className="py-3 px-4 text-left font-medium text-muted-foreground">Decision</th>
                  </tr>
                </thead>
                <tbody>
                  {requests.slice(0, 10).map((req) => (
                    <tr key={req.request_id} className="border-b border-border last:border-0">
                      <td className="py-3 px-4 font-mono text-xs">
                        {new Date(req.timestamp).toLocaleString()}
                      </td>
                      <td className="py-3 px-4 font-mono text-xs">{req.agent_id?.slice(0, 8)}...</td>
                      <td className="py-3 px-4 text-xs">{req.provider}/{req.model}</td>
                      <td className="py-3 px-4 text-xs">{Number(req.total_tokens).toLocaleString()}</td>
                      <td className="py-3 px-4 text-xs font-medium">${Number(req.cost_usd).toFixed(6)}</td>
                      <td className="py-3 px-4">
                        <Badge variant={req.policy_decision === "allow" ? "success" : "destructive"}>
                          {req.policy_decision}
                        </Badge>
                      </td>
                    </tr>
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
