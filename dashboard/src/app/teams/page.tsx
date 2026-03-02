"use client";

import { useCallback, useEffect, useState } from "react";
import { Users, Plus, RefreshCw, Trash2, X, ChevronDown, ChevronRight, FolderOpen } from "lucide-react";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@/components/ui/card";
import {
  getTeams,
  createTeam,
  deleteTeam,
  getProjects,
  createProject,
  deleteProject,
  type TeamData,
  type ProjectData,
} from "@/lib/api";

export default function TeamsPage() {
  const [teams, setTeams] = useState<TeamData[]>([]);
  const [projects, setProjects] = useState<Record<string, ProjectData[]>>({});
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);
  const [showTeamForm, setShowTeamForm] = useState(false);
  const [teamForm, setTeamForm] = useState({ name: "", budget_limit_monthly: 0 });
  const [expandedTeam, setExpandedTeam] = useState<string | null>(null);
  const [showProjectForm, setShowProjectForm] = useState<string | null>(null);
  const [projectForm, setProjectForm] = useState({ name: "", budget_limit_monthly: 0 });
  const [submitting, setSubmitting] = useState(false);

  const fetchData = useCallback(async () => {
    try {
      const teamsData = await getTeams();
      const sortedTeams = (teamsData.teams || []).sort((a, b) => a.name.localeCompare(b.name));
      setTeams(sortedTeams);

      const projectMap: Record<string, ProjectData[]> = {};
      for (const team of sortedTeams) {
        try {
          const projData = await getProjects(team.id);
          projectMap[team.id] = projData.projects || [];
        } catch {
          projectMap[team.id] = [];
        }
      }
      setProjects(projectMap);
      setError(null);
    } catch (e) {
      setError(e instanceof Error ? e.message : "Failed to fetch");
    } finally {
      setLoading(false);
    }
  }, []);

  useEffect(() => {
    fetchData();
    const interval = setInterval(fetchData, 10000);
    return () => clearInterval(interval);
  }, [fetchData]);

  const handleCreateTeam = async (e: React.FormEvent) => {
    e.preventDefault();
    setSubmitting(true);
    try {
      await createTeam(teamForm);
      setShowTeamForm(false);
      setTeamForm({ name: "", budget_limit_monthly: 0 });
      await fetchData();
    } catch (err) {
      setError(err instanceof Error ? err.message : "Failed to create team");
    } finally {
      setSubmitting(false);
    }
  };

  const handleCreateProject = async (teamId: string, e: React.FormEvent) => {
    e.preventDefault();
    setSubmitting(true);
    try {
      await createProject(teamId, projectForm);
      setShowProjectForm(null);
      setProjectForm({ name: "", budget_limit_monthly: 0 });
      await fetchData();
    } catch (err) {
      setError(err instanceof Error ? err.message : "Failed to create project");
    } finally {
      setSubmitting(false);
    }
  };

  const handleDeleteTeam = async (id: string) => {
    try {
      await deleteTeam(id);
      await fetchData();
    } catch (err) {
      setError(err instanceof Error ? err.message : "Failed to delete team");
    }
  };

  const handleDeleteProject = async (id: string) => {
    try {
      await deleteProject(id);
      await fetchData();
    } catch (err) {
      setError(err instanceof Error ? err.message : "Failed to delete project");
    }
  };

  return (
    <div className="p-8 space-y-8">
      <div className="flex items-center justify-between">
        <div>
          <h1 className="text-3xl font-bold tracking-tight">Teams & Projects</h1>
          <p className="text-muted-foreground mt-1">
            Organize agents into teams and projects for scoped governance.
          </p>
        </div>
        <div className="flex gap-2">
          <Button variant="ghost" size="sm" onClick={fetchData}>
            <RefreshCw className="h-4 w-4" />
          </Button>
          <Button onClick={() => setShowTeamForm(true)}>
            <Plus className="h-4 w-4" />
            New Team
          </Button>
        </div>
      </div>

      {error && (
        <div className="bg-destructive/10 text-destructive px-4 py-3 rounded-md text-sm">
          {error}
        </div>
      )}

      {showTeamForm && (
        <Card>
          <CardHeader>
            <div className="flex items-center justify-between">
              <div>
                <CardTitle className="text-lg">Create Team</CardTitle>
                <CardDescription>Teams group projects and agents together.</CardDescription>
              </div>
              <Button variant="ghost" size="sm" onClick={() => setShowTeamForm(false)}>
                <X className="h-4 w-4" />
              </Button>
            </div>
          </CardHeader>
          <CardContent>
            <form onSubmit={handleCreateTeam} className="flex gap-4 items-end">
              <div className="flex-1 space-y-1.5">
                <label className="text-sm font-medium">Team Name</label>
                <Input
                  placeholder="e.g. Engineering"
                  value={teamForm.name}
                  onChange={(e) => setTeamForm({ ...teamForm, name: e.target.value })}
                  required
                />
              </div>
              <div className="w-48 space-y-1.5">
                <label className="text-sm font-medium">Monthly Budget ($)</label>
                <Input
                  type="number"
                  step="0.01"
                  min="0"
                  value={teamForm.budget_limit_monthly}
                  onChange={(e) => setTeamForm({ ...teamForm, budget_limit_monthly: parseFloat(e.target.value) || 0 })}
                />
              </div>
              <Button type="submit" disabled={submitting}>
                {submitting ? "Creating..." : "Create"}
              </Button>
            </form>
          </CardContent>
        </Card>
      )}

      <Card>
        <CardHeader>
          <CardTitle className="text-lg">
            Teams
            {teams.length > 0 && (
              <span className="ml-2 text-sm font-normal text-muted-foreground">
                ({teams.length})
              </span>
            )}
          </CardTitle>
        </CardHeader>
        <CardContent>
          {loading ? (
            <div className="flex items-center justify-center py-16 text-muted-foreground">Loading...</div>
          ) : teams.length === 0 ? (
            <div className="flex flex-col items-center justify-center py-16 text-center">
              <Users className="h-12 w-12 text-muted-foreground/50 mb-4" />
              <h3 className="text-lg font-medium">No teams yet.</h3>
              <p className="text-muted-foreground text-sm mt-1">Create your first team to organize agents.</p>
            </div>
          ) : (
            <div className="space-y-2">
              {teams.map((team) => {
                const teamProjects = projects[team.id] || [];
                const isExpanded = expandedTeam === team.id;
                return (
                  <div key={team.id} className="border border-border rounded-lg">
                    <div
                      className="flex items-center justify-between px-4 py-3 cursor-pointer hover:bg-muted/50 transition-colors"
                      onClick={() => setExpandedTeam(isExpanded ? null : team.id)}
                    >
                      <div className="flex items-center gap-3">
                        {isExpanded
                          ? <ChevronDown className="h-4 w-4 text-muted-foreground" />
                          : <ChevronRight className="h-4 w-4 text-muted-foreground" />}
                        <Users className="h-4 w-4 text-muted-foreground" />
                        <span className="font-medium">{team.name}</span>
                        <span className="text-xs text-muted-foreground">
                          {teamProjects.length} project{teamProjects.length !== 1 ? "s" : ""}
                        </span>
                      </div>
                      <div className="flex items-center gap-2">
                        {team.budget_limit_monthly > 0 && (
                          <span className="text-xs text-muted-foreground">
                            Budget: ${Number(team.budget_limit_monthly).toFixed(2)}/mo
                          </span>
                        )}
                        <Button
                          variant="ghost"
                          size="sm"
                          onClick={(e) => { e.stopPropagation(); handleDeleteTeam(team.id); }}
                          className="text-destructive hover:text-destructive"
                        >
                          <Trash2 className="h-4 w-4" />
                        </Button>
                      </div>
                    </div>
                    {isExpanded && (
                      <div className="border-t border-border px-4 py-3 bg-muted/20 space-y-3">
                        <div className="grid grid-cols-2 gap-4 text-xs mb-3">
                          <div>
                            <span className="text-muted-foreground block mb-1">Team ID</span>
                            <span className="font-mono">{team.id}</span>
                          </div>
                          <div>
                            <span className="text-muted-foreground block mb-1">Created</span>
                            <span>{new Date(team.created_at).toLocaleDateString()}</span>
                          </div>
                        </div>
                        <div className="flex items-center justify-between">
                          <h4 className="text-sm font-medium">Projects</h4>
                          <Button
                            variant="outline"
                            size="sm"
                            onClick={() => setShowProjectForm(showProjectForm === team.id ? null : team.id)}
                          >
                            <Plus className="h-3 w-3" />
                            Add Project
                          </Button>
                        </div>
                        {showProjectForm === team.id && (
                          <form onSubmit={(e) => handleCreateProject(team.id, e)} className="flex gap-3 items-end">
                            <div className="flex-1 space-y-1">
                              <label className="text-xs font-medium">Project Name</label>
                              <Input
                                placeholder="e.g. Customer Support Bot"
                                value={projectForm.name}
                                onChange={(e) => setProjectForm({ ...projectForm, name: e.target.value })}
                                required
                              />
                            </div>
                            <div className="w-36 space-y-1">
                              <label className="text-xs font-medium">Budget ($/mo)</label>
                              <Input
                                type="number"
                                step="0.01"
                                min="0"
                                value={projectForm.budget_limit_monthly}
                                onChange={(e) => setProjectForm({ ...projectForm, budget_limit_monthly: parseFloat(e.target.value) || 0 })}
                              />
                            </div>
                            <Button type="submit" size="sm" disabled={submitting}>
                              {submitting ? "..." : "Add"}
                            </Button>
                          </form>
                        )}
                        {teamProjects.length === 0 ? (
                          <p className="text-xs text-muted-foreground py-2">No projects yet.</p>
                        ) : (
                          <div className="space-y-1">
                            {teamProjects.map((proj) => (
                              <div key={proj.id} className="flex items-center justify-between px-3 py-2 rounded-md bg-background border border-border">
                                <div className="flex items-center gap-2">
                                  <FolderOpen className="h-3.5 w-3.5 text-muted-foreground" />
                                  <span className="text-sm font-medium">{proj.name}</span>
                                  {proj.budget_limit_monthly > 0 && (
                                    <span className="text-xs text-muted-foreground">
                                      ${Number(proj.budget_limit_monthly).toFixed(2)}/mo
                                    </span>
                                  )}
                                </div>
                                <div className="flex items-center gap-2">
                                  <span className="text-xs text-muted-foreground font-mono">{proj.id.slice(0, 8)}...</span>
                                  <Button
                                    variant="ghost"
                                    size="sm"
                                    onClick={() => handleDeleteProject(proj.id)}
                                    className="text-destructive hover:text-destructive h-6 w-6 p-0"
                                  >
                                    <Trash2 className="h-3 w-3" />
                                  </Button>
                                </div>
                              </div>
                            ))}
                          </div>
                        )}
                      </div>
                    )}
                  </div>
                );
              })}
            </div>
          )}
        </CardContent>
      </Card>
    </div>
  );
}
