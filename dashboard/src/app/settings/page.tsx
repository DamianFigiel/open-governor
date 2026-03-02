"use client";

import { useCallback, useEffect, useState } from "react";
import { Key, Plus, RefreshCw, Trash2, X, Copy, Check, DollarSign } from "lucide-react";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@/components/ui/card";
import { Badge } from "@/components/ui/badge";
import {
  getAPIKeys, createAPIKey, deleteAPIKey, type APIKeyData,
  getPricing, refreshPricing, type PricingData,
} from "@/lib/api";

export default function SettingsPage() {
  const [keys, setKeys] = useState<APIKeyData[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);
  const [showForm, setShowForm] = useState(false);
  const [name, setName] = useState("");
  const [submitting, setSubmitting] = useState(false);
  const [newKey, setNewKey] = useState<string | null>(null);
  const [copied, setCopied] = useState(false);
  const [pricing, setPricing] = useState<PricingData[]>([]);
  const [pricingLoading, setPricingLoading] = useState(true);
  const [refreshingPricing, setRefreshingPricing] = useState(false);

  const fetchData = useCallback(async () => {
    try {
      const data = await getAPIKeys();
      setKeys((data.api_keys || []).sort((a: APIKeyData, b: APIKeyData) =>
        new Date(b.created_at).getTime() - new Date(a.created_at).getTime()
      ));
      setError(null);
    } catch (e) {
      setError(e instanceof Error ? e.message : "Failed to fetch");
    } finally {
      setLoading(false);
    }
  }, []);

  const fetchPricing = useCallback(async () => {
    try {
      const data = await getPricing();
      setPricing(data.pricing || []);
    } catch {
      // silent
    } finally {
      setPricingLoading(false);
    }
  }, []);

  useEffect(() => {
    fetchData();
    fetchPricing();
    const interval = setInterval(fetchData, 10000);
    return () => clearInterval(interval);
  }, [fetchData, fetchPricing]);

  const handleRefreshPricing = async () => {
    setRefreshingPricing(true);
    try {
      await refreshPricing();
      setTimeout(fetchPricing, 3000);
    } catch {
      // silent
    } finally {
      setRefreshingPricing(false);
    }
  };

  const handleCreate = async (e: React.FormEvent) => {
    e.preventDefault();
    setSubmitting(true);
    try {
      const result = await createAPIKey({ name });
      setNewKey(result.key);
      setShowForm(false);
      setName("");
      await fetchData();
    } catch (err) {
      setError(err instanceof Error ? err.message : "Failed to create key");
    } finally {
      setSubmitting(false);
    }
  };

  const handleDelete = async (id: string) => {
    try {
      await deleteAPIKey(id);
      await fetchData();
    } catch (err) {
      setError(err instanceof Error ? err.message : "Failed to revoke key");
    }
  };

  const handleCopy = () => {
    if (newKey) {
      navigator.clipboard.writeText(newKey);
      setCopied(true);
      setTimeout(() => setCopied(false), 2000);
    }
  };

  return (
    <div className="p-8 space-y-8">
      <div className="flex items-center justify-between">
        <div>
          <h1 className="text-3xl font-bold tracking-tight">Settings</h1>
          <p className="text-muted-foreground mt-1">
            Manage API keys for agent registration and integration.
          </p>
        </div>
        <div className="flex gap-2">
          <Button variant="ghost" size="sm" onClick={fetchData}>
            <RefreshCw className="h-4 w-4" />
          </Button>
          <Button onClick={() => setShowForm(true)}>
            <Plus className="h-4 w-4" />
            Create API Key
          </Button>
        </div>
      </div>

      {error && (
        <div className="bg-destructive/10 text-destructive px-4 py-3 rounded-md text-sm">
          {error}
        </div>
      )}

      {newKey && (
        <Card className="border-green-500/50 bg-green-500/5">
          <CardHeader>
            <div className="flex items-center justify-between">
              <CardTitle className="text-lg text-green-600">API Key Created</CardTitle>
              <Button variant="ghost" size="sm" onClick={() => setNewKey(null)}>
                <X className="h-4 w-4" />
              </Button>
            </div>
            <CardDescription>
              Copy this key now. It will not be shown again.
            </CardDescription>
          </CardHeader>
          <CardContent>
            <div className="flex items-center gap-2">
              <code className="flex-1 bg-muted px-4 py-2 rounded-md font-mono text-sm break-all">
                {newKey}
              </code>
              <Button variant="outline" size="sm" onClick={handleCopy}>
                {copied ? <Check className="h-4 w-4" /> : <Copy className="h-4 w-4" />}
              </Button>
            </div>
          </CardContent>
        </Card>
      )}

      {showForm && (
        <Card>
          <CardHeader>
            <div className="flex items-center justify-between">
              <div>
                <CardTitle className="text-lg">Create API Key</CardTitle>
                <CardDescription>API keys are used to authenticate agent registration requests.</CardDescription>
              </div>
              <Button variant="ghost" size="sm" onClick={() => setShowForm(false)}>
                <X className="h-4 w-4" />
              </Button>
            </div>
          </CardHeader>
          <CardContent>
            <form onSubmit={handleCreate} className="flex gap-4 items-end">
              <div className="flex-1 space-y-1.5">
                <label className="text-sm font-medium">Key Name</label>
                <Input
                  placeholder="e.g. Production Key"
                  value={name}
                  onChange={(e) => setName(e.target.value)}
                  required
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
            API Keys
            {keys.length > 0 && (
              <span className="ml-2 text-sm font-normal text-muted-foreground">
                ({keys.length})
              </span>
            )}
          </CardTitle>
        </CardHeader>
        <CardContent>
          {loading ? (
            <div className="flex items-center justify-center py-16 text-muted-foreground">Loading...</div>
          ) : keys.length === 0 ? (
            <div className="flex flex-col items-center justify-center py-16 text-center">
              <Key className="h-12 w-12 text-muted-foreground/50 mb-4" />
              <h3 className="text-lg font-medium">No API keys yet.</h3>
              <p className="text-muted-foreground text-sm mt-1">Create an API key to enable agent registration.</p>
            </div>
          ) : (
            <div className="space-y-2">
              {keys.map((k) => (
                <div
                  key={k.id}
                  className="flex items-center justify-between px-4 py-3 rounded-lg border border-border"
                >
                  <div className="flex items-center gap-3">
                    <Key className="h-4 w-4 text-muted-foreground" />
                    <div>
                      <p className="font-medium text-sm">{k.name}</p>
                      <p className="text-xs text-muted-foreground font-mono">{k.key_prefix}...</p>
                    </div>
                  </div>
                  <div className="flex items-center gap-3">
                    <Badge variant={k.revoked ? "destructive" : "secondary"}>
                      {k.revoked ? "Revoked" : "Active"}
                    </Badge>
                    <span className="text-xs text-muted-foreground">
                      {new Date(k.created_at).toLocaleDateString()}
                    </span>
                    {!k.revoked && (
                      <Button
                        variant="ghost"
                        size="sm"
                        onClick={() => handleDelete(k.id)}
                        className="text-destructive hover:text-destructive"
                      >
                        <Trash2 className="h-4 w-4" />
                      </Button>
                    )}
                  </div>
                </div>
              ))}
            </div>
          )}
        </CardContent>
      </Card>

      <Card>
        <CardHeader>
          <div className="flex items-center justify-between">
            <div>
              <CardTitle className="text-lg">
                Model Pricing
                {pricing.length > 0 && (
                  <span className="ml-2 text-sm font-normal text-muted-foreground">
                    ({pricing.length} models)
                  </span>
                )}
              </CardTitle>
              <CardDescription>
                Per-token costs used for usage tracking. Refresh to sync with latest provider rates.
              </CardDescription>
            </div>
            <Button
              variant="outline"
              size="sm"
              onClick={handleRefreshPricing}
              disabled={refreshingPricing}
            >
              <RefreshCw className={`h-4 w-4 mr-2 ${refreshingPricing ? "animate-spin" : ""}`} />
              {refreshingPricing ? "Refreshing..." : "Refresh from Providers"}
            </Button>
          </div>
        </CardHeader>
        <CardContent>
          {pricingLoading ? (
            <div className="flex items-center justify-center py-16 text-muted-foreground">Loading...</div>
          ) : pricing.length === 0 ? (
            <div className="flex flex-col items-center justify-center py-16 text-center">
              <DollarSign className="h-12 w-12 text-muted-foreground/50 mb-4" />
              <h3 className="text-lg font-medium">No pricing data yet.</h3>
              <p className="text-muted-foreground text-sm mt-1">
                Click &quot;Refresh from Providers&quot; to fetch the latest model pricing.
              </p>
            </div>
          ) : (
            <div className="overflow-x-auto">
              <table className="w-full text-sm">
                <thead>
                  <tr className="border-b border-border">
                    <th className="py-3 px-4 text-left font-medium text-muted-foreground">Provider</th>
                    <th className="py-3 px-4 text-left font-medium text-muted-foreground">Model</th>
                    <th className="py-3 px-4 text-right font-medium text-muted-foreground">Input Cost / 1M tokens</th>
                    <th className="py-3 px-4 text-right font-medium text-muted-foreground">Output Cost / 1M tokens</th>
                    <th className="py-3 px-4 text-right font-medium text-muted-foreground">Updated</th>
                  </tr>
                </thead>
                <tbody>
                  {pricing.map((p) => (
                    <tr key={p.id} className="border-b border-border last:border-0">
                      <td className="py-3 px-4">
                        <Badge variant="secondary">{p.provider}</Badge>
                      </td>
                      <td className="py-3 px-4 font-mono text-xs">{p.model}</td>
                      <td className="py-3 px-4 text-right font-mono text-xs">
                        ${(p.input_cost_per_token * 1_000_000).toFixed(2)}
                      </td>
                      <td className="py-3 px-4 text-right font-mono text-xs">
                        ${(p.output_cost_per_token * 1_000_000).toFixed(2)}
                      </td>
                      <td className="py-3 px-4 text-right text-xs text-muted-foreground">
                        {new Date(p.updated_at).toLocaleDateString()}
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
