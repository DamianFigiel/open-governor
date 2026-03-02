"use client";

import { useCallback, useEffect, useState } from "react";
import { Power, Plus, RefreshCw, Trash2, X, ChevronDown, ChevronRight } from "lucide-react";
import { Button } from "@/components/ui/button";
import { Badge } from "@/components/ui/badge";
import { Input } from "@/components/ui/input";
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@/components/ui/card";
import {
  getKillSwitchRules,
  createKillSwitchRule,
  updateKillSwitchRule,
  deleteKillSwitchRule,
  getAgents,
  getTeams,
  getProjects,
  type KillSwitchRule,
  type AgentData,
  type TeamData,
  type ProjectData,
} from "@/lib/api";

const defaultForm = {
  name: "",
  scope: "global" as "global" | "agent" | "team" | "project",
  scope_id: "",
  threshold_amount: 10,
  threshold_window: "1d",
  action: "suspend" as "suspend" | "throttle" | "alert",
  enabled: true,
};

function windowLabel(w: string) {
  switch (w) {
    case "1h": return "per hour";
    case "6h": return "per 6 hours";
    case "1d": return "per day";
    case "7d": return "per week";
    case "30d": return "per month";
    default: return w;
  }
}

function actionBadge(action: string) {
  switch (action) {
    case "suspend":
      return <Badge variant="destructive">Suspend</Badge>;
    case "throttle":
      return <Badge variant="warning">Throttle</Badge>;
    case "alert":
      return <Badge variant="secondary">Alert</Badge>;
    default:
      return <Badge variant="secondary">{action}</Badge>;
  }
}

export default function KillSwitchesPage() {
  const [rules, setRules] = useState<KillSwitchRule[]>([]);
  const [agents, setAgents] = useState<AgentData[]>([]);
  const [teams, setTeams] = useState<TeamData[]>([]);
  const [projectsList, setProjectsList] = useState<ProjectData[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);
  const [showForm, setShowForm] = useState(false);
  const [form, setForm] = useState(defaultForm);
  const [submitting, setSubmitting] = useState(false);
  const [expandedRow, setExpandedRow] = useState<string | null>(null);

  const fetchData = useCallback(async () => {
    try {
      const [rulesData, agentsData, teamsData, projectsData] = await Promise.all([
        getKillSwitchRules(),
        getAgents(),
        getTeams(),
        getProjects(),
      ]);
      const sortedRules = (rulesData.rules || []).sort((a, b) =>
        new Date(b.created_at).getTime() - new Date(a.created_at).getTime()
      );
      setRules(sortedRules);
      setAgents(agentsData.agents || []);
      setTeams(teamsData.teams || []);
      setProjectsList(projectsData.projects || []);
      setError(null);
    } catch (e) {
      setError(e instanceof Error ? e.message : "Failed to fetch");
    } finally {
      setLoading(false);
    }
  }, []);

  useEffect(() => {
    fetchData();
    const interval = setInterval(fetchData, 5000);
    return () => clearInterval(interval);
  }, [fetchData]);

  const handleCreate = async (e: React.FormEvent) => {
    e.preventDefault();
    setSubmitting(true);
    try {
      const scopeId = form.scope === "global"
        ? "00000000-0000-0000-0000-000000000000"
        : form.scope_id;
      await createKillSwitchRule({
        ...form,
        scope: form.scope === "global" ? "team" : form.scope,
        scope_id: scopeId,
      });
      setShowForm(false);
      setForm(defaultForm);
      await fetchData();
    } catch (err) {
      setError(err instanceof Error ? err.message : "Failed to create rule");
    } finally {
      setSubmitting(false);
    }
  };

  const handleToggle = async (rule: KillSwitchRule) => {
    try {
      await updateKillSwitchRule(rule.id, { enabled: !rule.enabled });
      await fetchData();
    } catch (err) {
      setError(err instanceof Error ? err.message : "Failed to update rule");
    }
  };

  const handleDelete = async (id: string) => {
    try {
      await deleteKillSwitchRule(id);
      await fetchData();
    } catch (err) {
      setError(err instanceof Error ? err.message : "Failed to delete rule");
    }
  };

  const enabledCount = rules.filter((r) => r.enabled).length;

  return (
    <div className="p-8 space-y-8">
      <div className="flex items-center justify-between">
        <div>
          <h1 className="text-3xl font-bold tracking-tight">Kill Switches</h1>
          <p className="text-muted-foreground mt-1">
            Set spending limits to automatically suspend, throttle, or alert when agents exceed budgets.
          </p>
        </div>
        <div className="flex gap-2">
          <Button variant="ghost" size="sm" onClick={fetchData}>
            <RefreshCw className="h-4 w-4" />
          </Button>
          <Button onClick={() => setShowForm(true)}>
            <Plus className="h-4 w-4" />
            New Rule
          </Button>
        </div>
      </div>

      {error && (
        <div className="bg-destructive/10 text-destructive px-4 py-3 rounded-md text-sm">
          {error}
        </div>
      )}

      {showForm && (
        <Card>
          <CardHeader>
            <div className="flex items-center justify-between">
              <div>
                <CardTitle className="text-lg">Create Kill Switch Rule</CardTitle>
                <CardDescription>
                  Define a spending threshold that triggers an automatic action.
                </CardDescription>
              </div>
              <Button variant="ghost" size="sm" onClick={() => setShowForm(false)}>
                <X className="h-4 w-4" />
              </Button>
            </div>
          </CardHeader>
          <CardContent>
            <form onSubmit={handleCreate} className="space-y-4">
              <div className="grid grid-cols-2 gap-4">
                <div className="space-y-1.5">
                  <label className="text-sm font-medium">Rule Name</label>
                  <Input
                    placeholder="e.g. Daily budget cap"
                    value={form.name}
                    onChange={(e) => setForm({ ...form, name: e.target.value })}
                    required
                  />
                </div>
                <div className="space-y-1.5">
                  <label className="text-sm font-medium">Scope</label>
                  <select
                    className="flex h-10 w-full rounded-md border border-input bg-background px-3 py-2 text-sm ring-offset-background focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring"
                    value={form.scope}
                    onChange={(e) => setForm({ ...form, scope: e.target.value as typeof form.scope, scope_id: "" })}
                  >
                    <option value="global">Global (all agents)</option>
                    <option value="agent">Specific Agent</option>
                    <option value="team">Team</option>
                    <option value="project">Project</option>
                  </select>
                </div>
              </div>

              {form.scope === "agent" && (
                <div className="space-y-1.5">
                  <label className="text-sm font-medium">Select Agent</label>
                  <select
                    className="flex h-10 w-full rounded-md border border-input bg-background px-3 py-2 text-sm ring-offset-background focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring"
                    value={form.scope_id}
                    onChange={(e) => setForm({ ...form, scope_id: e.target.value })}
                    required
                  >
                    <option value="">Choose an agent...</option>
                    {agents.map((a) => (
                      <option key={a.id} value={a.id}>
                        {a.name} ({a.model_provider}/{a.model_name})
                      </option>
                    ))}
                  </select>
                </div>
              )}

              {form.scope === "team" && (
                <div className="space-y-1.5">
                  <label className="text-sm font-medium">Team</label>
                  <select
                    className="flex h-10 w-full rounded-md border border-input bg-background px-3 py-2 text-sm ring-offset-background focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring"
                    value={form.scope_id}
                    onChange={(e) => setForm({ ...form, scope_id: e.target.value })}
                    required
                  >
                    <option value="">Select a team...</option>
                    {teams.map((t) => (
                      <option key={t.id} value={t.id}>{t.name}</option>
                    ))}
                  </select>
                </div>
              )}
              {form.scope === "project" && (
                <div className="space-y-1.5">
                  <label className="text-sm font-medium">Project</label>
                  <select
                    className="flex h-10 w-full rounded-md border border-input bg-background px-3 py-2 text-sm ring-offset-background focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring"
                    value={form.scope_id}
                    onChange={(e) => setForm({ ...form, scope_id: e.target.value })}
                    required
                  >
                    <option value="">Select a project...</option>
                    {projectsList.map((p) => (
                      <option key={p.id} value={p.id}>{p.name}</option>
                    ))}
                  </select>
                </div>
              )}

              <div className="grid grid-cols-3 gap-4">
                <div className="space-y-1.5">
                  <label className="text-sm font-medium">Spending Threshold ($)</label>
                  <Input
                    type="number"
                    step="0.01"
                    min="0.01"
                    value={form.threshold_amount}
                    onChange={(e) => setForm({ ...form, threshold_amount: parseFloat(e.target.value) || 0 })}
                    required
                  />
                </div>
                <div className="space-y-1.5">
                  <label className="text-sm font-medium">Time Window</label>
                  <select
                    className="flex h-10 w-full rounded-md border border-input bg-background px-3 py-2 text-sm ring-offset-background focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring"
                    value={form.threshold_window}
                    onChange={(e) => setForm({ ...form, threshold_window: e.target.value })}
                  >
                    <option value="1h">1 Hour</option>
                    <option value="6h">6 Hours</option>
                    <option value="1d">1 Day</option>
                    <option value="7d">7 Days</option>
                    <option value="30d">30 Days</option>
                  </select>
                </div>
                <div className="space-y-1.5">
                  <label className="text-sm font-medium">Action</label>
                  <select
                    className="flex h-10 w-full rounded-md border border-input bg-background px-3 py-2 text-sm ring-offset-background focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring"
                    value={form.action}
                    onChange={(e) => setForm({ ...form, action: e.target.value as typeof form.action })}
                  >
                    <option value="suspend">Suspend (block all requests)</option>
                    <option value="throttle">Throttle (rate limit)</option>
                    <option value="alert">Alert only</option>
                  </select>
                </div>
              </div>

              <div className="flex items-center gap-2">
                <input
                  type="checkbox"
                  id="ks-enabled"
                  checked={form.enabled}
                  onChange={(e) => setForm({ ...form, enabled: e.target.checked })}
                  className="rounded border-input"
                />
                <label htmlFor="ks-enabled" className="text-sm font-medium">Enabled immediately</label>
              </div>

              <div className="flex justify-end gap-2">
                <Button type="button" variant="ghost" onClick={() => setShowForm(false)}>
                  Cancel
                </Button>
                <Button type="submit" disabled={submitting}>
                  {submitting ? "Creating..." : "Create Rule"}
                </Button>
              </div>
            </form>
          </CardContent>
        </Card>
      )}

      <Card>
        <CardHeader>
          <CardTitle className="text-lg">
            Active Rules
            {rules.length > 0 && (
              <span className="ml-2 text-sm font-normal text-muted-foreground">
                ({enabledCount} active of {rules.length})
              </span>
            )}
          </CardTitle>
        </CardHeader>
        <CardContent>
          {loading ? (
            <div className="flex items-center justify-center py-16 text-muted-foreground">
              Loading...
            </div>
          ) : rules.length === 0 ? (
            <div className="flex flex-col items-center justify-center py-16 text-center">
              <Power className="h-12 w-12 text-muted-foreground/50 mb-4" />
              <h3 className="text-lg font-medium">No kill switch rules configured.</h3>
              <p className="text-muted-foreground text-sm mt-1">
                Create your first rule to set spending limits for AI agents.
              </p>
            </div>
          ) : (
            <div className="overflow-x-auto">
              <table className="w-full text-sm">
                <thead>
                  <tr className="border-b border-border">
                    <th className="py-3 px-4 text-left font-medium text-muted-foreground w-8"></th>
                    <th className="py-3 px-4 text-left font-medium text-muted-foreground">Name</th>
                    <th className="py-3 px-4 text-left font-medium text-muted-foreground">Scope</th>
                    <th className="py-3 px-4 text-left font-medium text-muted-foreground">Threshold</th>
                    <th className="py-3 px-4 text-left font-medium text-muted-foreground">Window</th>
                    <th className="py-3 px-4 text-left font-medium text-muted-foreground">Action</th>
                    <th className="py-3 px-4 text-left font-medium text-muted-foreground">Status</th>
                    <th className="py-3 px-4 text-left font-medium text-muted-foreground">Controls</th>
                  </tr>
                </thead>
                <tbody>
                  {rules.map((rule) => {
                    const agentName = rule.scope === "agent"
                      ? agents.find((a) => a.id === rule.scope_id)?.name
                      : undefined;
                    return (
                      <>
                        <tr
                          key={rule.id}
                          className="border-b border-border last:border-0 cursor-pointer hover:bg-muted/50 transition-colors"
                          onClick={() => setExpandedRow(expandedRow === rule.id ? null : rule.id)}
                        >
                          <td className="py-3 px-4">
                            {expandedRow === rule.id
                              ? <ChevronDown className="h-4 w-4 text-muted-foreground" />
                              : <ChevronRight className="h-4 w-4 text-muted-foreground" />}
                          </td>
                          <td className="py-3 px-4 font-medium">{rule.name || "Unnamed rule"}</td>
                          <td className="py-3 px-4">
                            <span className="capitalize">{rule.scope}</span>
                            {agentName && (
                              <span className="text-muted-foreground ml-1">({agentName})</span>
                            )}
                          </td>
                          <td className="py-3 px-4 font-medium">${Number(rule.threshold_amount).toFixed(2)}</td>
                          <td className="py-3 px-4">{windowLabel(rule.threshold_window)}</td>
                          <td className="py-3 px-4">{actionBadge(rule.action)}</td>
                          <td className="py-3 px-4">
                            <Badge variant={rule.enabled ? "success" : "secondary"}>
                              {rule.enabled ? "Active" : "Disabled"}
                            </Badge>
                          </td>
                          <td className="py-3 px-4">
                            <div className="flex gap-1">
                              <Button
                                variant="ghost"
                                size="sm"
                                onClick={(e) => { e.stopPropagation(); handleToggle(rule); }}
                                className={rule.enabled ? "text-yellow-500 hover:text-yellow-500" : "text-green-500 hover:text-green-500"}
                              >
                                <Power className="h-4 w-4" />
                              </Button>
                              <Button
                                variant="ghost"
                                size="sm"
                                onClick={(e) => { e.stopPropagation(); handleDelete(rule.id); }}
                                className="text-destructive hover:text-destructive"
                              >
                                <Trash2 className="h-4 w-4" />
                              </Button>
                            </div>
                          </td>
                        </tr>
                        {expandedRow === rule.id && (
                          <tr key={`${rule.id}-detail`} className="border-b border-border bg-muted/30">
                            <td colSpan={8} className="px-8 py-4">
                              <div className="grid grid-cols-2 md:grid-cols-4 gap-4 text-xs">
                                <div>
                                  <span className="text-muted-foreground block mb-1">Rule ID</span>
                                  <span className="font-mono">{rule.id}</span>
                                </div>
                                <div>
                                  <span className="text-muted-foreground block mb-1">Scope</span>
                                  <span className="font-medium capitalize">{rule.scope}</span>
                                </div>
                                <div>
                                  <span className="text-muted-foreground block mb-1">Scope ID</span>
                                  <span className="font-mono">{rule.scope_id}</span>
                                  {agentName && (
                                    <span className="block text-muted-foreground mt-0.5">{agentName}</span>
                                  )}
                                </div>
                                <div>
                                  <span className="text-muted-foreground block mb-1">Created</span>
                                  <span className="font-mono">{new Date(rule.created_at).toLocaleString()}</span>
                                </div>
                                <div>
                                  <span className="text-muted-foreground block mb-1">Threshold</span>
                                  <span className="font-medium text-lg">${Number(rule.threshold_amount).toFixed(2)}</span>
                                </div>
                                <div>
                                  <span className="text-muted-foreground block mb-1">Time Window</span>
                                  <span className="font-medium">{windowLabel(rule.threshold_window)}</span>
                                </div>
                                <div>
                                  <span className="text-muted-foreground block mb-1">Action When Triggered</span>
                                  {actionBadge(rule.action)}
                                </div>
                                <div>
                                  <span className="text-muted-foreground block mb-1">Status</span>
                                  <Badge variant={rule.enabled ? "success" : "secondary"}>
                                    {rule.enabled ? "Active" : "Disabled"}
                                  </Badge>
                                </div>
                              </div>
                            </td>
                          </tr>
                        )}
                      </>
                    );
                  })}
                </tbody>
              </table>
            </div>
          )}
        </CardContent>
      </Card>
    </div>
  );
}
