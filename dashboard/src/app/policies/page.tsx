"use client";

import { useCallback, useEffect, useState } from "react";
import { FileText, Plus, RefreshCw, Trash2, X, ChevronDown, ChevronRight } from "lucide-react";
import { Button } from "@/components/ui/button";
import { Badge } from "@/components/ui/badge";
import { Input } from "@/components/ui/input";
import {
  Card,
  CardContent,
  CardHeader,
  CardTitle,
} from "@/components/ui/card";
import { getPolicies, createPolicy, deletePolicy, getTeams, getProjects, type PolicyData, type TeamData, type ProjectData } from "@/lib/api";

const defaultForm = {
  name: "",
  scope: "global",
  scope_id: "",
  priority: 50,
  enabled: true,
  rego_content: `package governor.custom

default allow = true

deny[msg] {
  msg := "custom policy violation"
}`,
};

export default function PoliciesPage() {
  const [policiesList, setPolicies] = useState<PolicyData[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);
  const [showForm, setShowForm] = useState(false);
  const [form, setForm] = useState(defaultForm);
  const [submitting, setSubmitting] = useState(false);
  const [expandedRow, setExpandedRow] = useState<string | null>(null);
  const [teams, setTeams] = useState<TeamData[]>([]);
  const [projectsList, setProjectsList] = useState<ProjectData[]>([]);

  const fetchPolicies = useCallback(async () => {
    try {
      const [data, teamsData, projectsData] = await Promise.all([
        getPolicies(),
        getTeams(),
        getProjects(),
      ]);
      const sorted = (data.policies || []).sort((a, b) => a.name.localeCompare(b.name));
      setPolicies(sorted);
      setTeams(teamsData.teams || []);
      setProjectsList(projectsData.projects || []);
      setError(null);
    } catch (e) {
      setError(e instanceof Error ? e.message : "Failed to fetch policies");
    } finally {
      setLoading(false);
    }
  }, []);

  useEffect(() => {
    fetchPolicies();
    const interval = setInterval(fetchPolicies, 5000);
    return () => clearInterval(interval);
  }, [fetchPolicies]);

  const handleCreate = async (e: React.FormEvent) => {
    e.preventDefault();
    setSubmitting(true);
    try {
      await createPolicy({ ...form, scope_id: form.scope === "global" ? "" : form.scope_id });
      setShowForm(false);
      setForm(defaultForm);
      await fetchPolicies();
    } catch (err) {
      setError(err instanceof Error ? err.message : "Failed to create policy");
    } finally {
      setSubmitting(false);
    }
  };

  const handleDelete = async (id: string) => {
    try {
      await deletePolicy(id);
      await fetchPolicies();
    } catch (err) {
      setError(err instanceof Error ? err.message : "Failed to delete policy");
    }
  };

  return (
    <div className="p-8 space-y-8">
      <div className="flex items-center justify-between">
        <div>
          <h1 className="text-3xl font-bold tracking-tight">Policies</h1>
          <p className="text-muted-foreground mt-1">
            Configure governance policies for your AI agents.
          </p>
        </div>
        <div className="flex gap-2">
          <Button variant="ghost" size="sm" onClick={fetchPolicies}>
            <RefreshCw className="h-4 w-4" />
          </Button>
          <Button onClick={() => setShowForm(true)}>
            <Plus className="h-4 w-4" />
            Create Policy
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
              <CardTitle className="text-lg">Create New Policy</CardTitle>
              <Button variant="ghost" size="sm" onClick={() => setShowForm(false)}>
                <X className="h-4 w-4" />
              </Button>
            </div>
          </CardHeader>
          <CardContent>
            <form onSubmit={handleCreate} className="space-y-4">
              <div className="grid grid-cols-3 gap-4">
                <div className="space-y-1.5">
                  <label className="text-sm font-medium">Policy Name</label>
                  <Input
                    placeholder="My Policy"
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
                    onChange={(e) => setForm({ ...form, scope: e.target.value, scope_id: "" })}
                  >
                    <option value="global">Global</option>
                    <option value="team">Team</option>
                    <option value="project">Project</option>
                  </select>
                </div>
                <div className="space-y-1.5">
                  <label className="text-sm font-medium">Priority</label>
                  <Input
                    type="number"
                    value={form.priority}
                    onChange={(e) => setForm({ ...form, priority: parseInt(e.target.value) || 0 })}
                    required
                  />
                </div>
              </div>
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
              <div className="space-y-1.5">
                <label className="text-sm font-medium">Rego Policy</label>
                <textarea
                  className="flex w-full rounded-md border border-input bg-background px-3 py-2 text-sm ring-offset-background placeholder:text-muted-foreground focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring font-mono min-h-[120px]"
                  value={form.rego_content}
                  onChange={(e) => setForm({ ...form, rego_content: e.target.value })}
                  required
                />
              </div>
              <div className="flex items-center gap-2">
                <input
                  type="checkbox"
                  id="enabled"
                  checked={form.enabled}
                  onChange={(e) => setForm({ ...form, enabled: e.target.checked })}
                  className="rounded border-input"
                />
                <label htmlFor="enabled" className="text-sm font-medium">Enabled</label>
              </div>
              <div className="flex justify-end gap-2">
                <Button type="button" variant="ghost" onClick={() => setShowForm(false)}>
                  Cancel
                </Button>
                <Button type="submit" disabled={submitting}>
                  {submitting ? "Creating..." : "Create Policy"}
                </Button>
              </div>
            </form>
          </CardContent>
        </Card>
      )}

      <Card>
        <CardHeader>
          <CardTitle className="text-lg">
            Policy Rules
            {policiesList.length > 0 && (
              <span className="ml-2 text-sm font-normal text-muted-foreground">
                ({policiesList.length} polic{policiesList.length !== 1 ? "ies" : "y"})
              </span>
            )}
          </CardTitle>
        </CardHeader>
        <CardContent>
          {loading ? (
            <div className="flex items-center justify-center py-16 text-muted-foreground">
              Loading...
            </div>
          ) : policiesList.length === 0 ? (
            <div className="flex flex-col items-center justify-center py-16 text-center">
              <FileText className="h-12 w-12 text-muted-foreground/50 mb-4" />
              <h3 className="text-lg font-medium">No policies configured yet.</h3>
              <p className="text-muted-foreground text-sm mt-1">
                Create your first policy to define governance rules.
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
                    <th className="py-3 px-4 text-left font-medium text-muted-foreground">Priority</th>
                    <th className="py-3 px-4 text-left font-medium text-muted-foreground">Status</th>
                    <th className="py-3 px-4 text-left font-medium text-muted-foreground">Actions</th>
                  </tr>
                </thead>
                <tbody>
                  {policiesList.map((policy) => (
                    <>
                      <tr
                        key={policy.id}
                        className="border-b border-border last:border-0 cursor-pointer hover:bg-muted/50 transition-colors"
                        onClick={() => setExpandedRow(expandedRow === policy.id ? null : policy.id)}
                      >
                        <td className="py-3 px-4">
                          {expandedRow === policy.id
                            ? <ChevronDown className="h-4 w-4 text-muted-foreground" />
                            : <ChevronRight className="h-4 w-4 text-muted-foreground" />}
                        </td>
                        <td className="py-3 px-4 font-medium">{policy.name}</td>
                        <td className="py-3 px-4">{policy.scope}</td>
                        <td className="py-3 px-4">{policy.priority}</td>
                        <td className="py-3 px-4">
                          <Badge variant={policy.enabled ? "success" : "secondary"}>
                            {policy.enabled ? "Enabled" : "Disabled"}
                          </Badge>
                        </td>
                        <td className="py-3 px-4">
                          <Button
                            variant="ghost"
                            size="sm"
                            onClick={(e) => { e.stopPropagation(); handleDelete(policy.id); }}
                            className="text-destructive hover:text-destructive"
                          >
                            <Trash2 className="h-4 w-4" />
                          </Button>
                        </td>
                      </tr>
                      {expandedRow === policy.id && (
                        <tr key={`${policy.id}-detail`} className="border-b border-border bg-muted/30">
                          <td colSpan={6} className="px-8 py-4">
                            <div className="space-y-3">
                              <div className="grid grid-cols-3 gap-4 text-xs">
                                <div>
                                  <span className="text-muted-foreground block mb-1">Policy ID</span>
                                  <span className="font-mono">{policy.id}</span>
                                </div>
                                <div>
                                  <span className="text-muted-foreground block mb-1">Scope</span>
                                  <span className="font-medium">{policy.scope}</span>
                                </div>
                                <div>
                                  <span className="text-muted-foreground block mb-1">Priority</span>
                                  <span className="font-medium">{policy.priority}</span>
                                </div>
                              </div>
                              <div>
                                <span className="text-xs text-muted-foreground block mb-2">Rego Policy Content</span>
                                <pre className="bg-background border border-border rounded-md p-4 text-xs font-mono overflow-x-auto whitespace-pre-wrap">
                                  {policy.rego_content}
                                </pre>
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
