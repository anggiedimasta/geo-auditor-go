import { useState } from "react";
import { useMutation } from "@tanstack/react-query";

interface GeoCheck {
  name: string;
  passed: boolean;
  weight: number;
  detail: string;
  category: string;
  priority: string;
  howToFix: string;
}

interface GeoCategory {
  name: string;
  score: number;
  maxScore: number;
  percentage: number;
  checks: GeoCheck[];
}

interface GeoReport {
  url: string;
  score: number;
  maxScore: number;
  percentage: number;
  grade: string;
  categories: GeoCategory[];
  checks: GeoCheck[];
  fixes: string[];
}

async function auditUrl(url: string): Promise<GeoReport> {
  const res = await fetch(`/api/audit?url=${encodeURIComponent(url)}`);
  if (!res.ok) throw new Error("Audit failed");
  return res.json();
}

function ScoreColor(percentage: number): string {
  if (percentage >= 70) return "text-green-400";
  if (percentage >= 40) return "text-yellow-400";
  return "text-red-400";
}

function PriorityBadge({ priority }: { priority: string }) {
  const colors: Record<string, string> = {
    high: "bg-red-900/50 text-red-300",
    medium: "bg-yellow-900/50 text-yellow-300",
    low: "bg-blue-900/50 text-blue-300",
  };
  return (
    <span className={`text-xs px-2 py-0.5 rounded ${colors[priority] ?? "bg-gray-700 text-gray-300"}`}>
      {priority}
    </span>
  );
}

export function App() {
  const [url, setUrl] = useState("https://lionparcel.com");
  const mutation = useMutation({ mutationFn: auditUrl });

  return (
    <div className="min-h-screen bg-background text-foreground p-8">
      <div className="max-w-4xl mx-auto">
        <h1 className="text-2xl font-semibold tracking-tight mb-1">GEO Auditor</h1>
        <p className="text-muted-foreground mb-6">
          Detailed Generative Engine Optimization readiness audit
        </p>

        <div className="flex gap-3 mb-6">
          <input
            type="text"
            value={url}
            onChange={(e) => setUrl(e.target.value)}
            placeholder="https://example.com"
            className="flex-1 px-4 py-2 rounded-md border border-input bg-background text-foreground focus:outline-none focus:ring-2 focus:ring-ring"
          />
          <button
            onClick={() => mutation.mutate(url)}
            disabled={mutation.isPending}
            className="px-6 py-2 rounded-md bg-primary text-primary-foreground font-medium hover:bg-primary/90 disabled:opacity-50"
          >
            {mutation.isPending ? "Scanning..." : "Scan"}
          </button>
        </div>

        {mutation.isError && (
          <div className="text-destructive mb-4">
            Error: {mutation.error?.message}
          </div>
        )}

        {mutation.data && (
          <div>
            {/* Score + Grade */}
            <div className="flex items-center gap-6 mb-6">
              <span className={`text-4xl font-bold ${ScoreColor(mutation.data.percentage)}`}>
                {mutation.data.score}/{mutation.data.maxScore} ({mutation.data.percentage}%)
              </span>
              <span className="text-2xl font-bold px-4 py-1 rounded-lg bg-secondary text-secondary-foreground">
                {mutation.data.grade}
              </span>
            </div>

            {/* Category scores */}
            <div className="grid grid-cols-2 md:grid-cols-4 gap-4 mb-6">
              {mutation.data.categories.map((cat) => (
                <div key={cat.name} className="bg-card border border-border rounded-lg p-4">
                  <h3 className="text-xs font-medium text-muted-foreground uppercase tracking-wide mb-2">
                    {cat.name}
                  </h3>
                  <div className="h-2 bg-muted rounded-full overflow-hidden mb-2">
                    <div
                      className="h-full rounded-full transition-all"
                      style={{
                        width: `${cat.percentage}%`,
                        backgroundColor:
                          cat.percentage >= 70 ? "oklch(0.6 0.15 150)" :
                          cat.percentage >= 40 ? "oklch(0.72 0.16 70)" : "oklch(0.577 0.245 27.325)",
                      }}
                    />
                  </div>
                  <div className="font-semibold">
                    {cat.score}/{cat.maxScore} ({cat.percentage}%)
                  </div>
                </div>
              ))}
            </div>

            {/* Detailed checks by category */}
            {mutation.data.categories.map((cat) => (
              <div key={cat.name} className="mb-6">
                <h2 className="text-lg font-semibold tracking-tight mb-3 border-b border-border pb-2">
                  {cat.name}
                </h2>
                <div className="space-y-2">
                  {cat.checks.map((c) => (
                    <div key={c.name} className="flex items-start gap-3 p-3 rounded-lg bg-card border border-border">
                      <span className="text-lg flex-shrink-0">{c.passed ? "Pass" : "Fail"}</span>
                      <div className="flex-1">
                        <div className="flex items-center gap-2">
                          <span className="font-medium">{c.name}</span>
                          <span className="text-xs text-muted-foreground">({c.weight}pts)</span>
                          {!c.passed && <PriorityBadge priority={c.priority} />}
                        </div>
                        <div className="text-sm text-muted-foreground mt-1">{c.detail}</div>
                      </div>
                    </div>
                  ))}
                </div>
              </div>
            ))}

            {/* Priority fixes */}
            {mutation.data.fixes.length > 0 && (
              <div className="bg-destructive/10 border border-destructive/30 rounded-lg p-4 mb-6">
                <h3 className="text-destructive font-semibold mb-2">Priority fixes</h3>
                <ul className="list-disc list-inside space-y-1">
                  {mutation.data.fixes.map((f, i) => (
                    <li key={i} className="text-sm text-destructive/80">{f}</li>
                  ))}
                </ul>
              </div>
            )}

            {/* How to fix */}
            {mutation.data.checks.filter((c) => !c.passed && c.howToFix).length > 0 && (
              <div className="bg-card border border-border rounded-lg p-4">
                <h3 className="font-semibold mb-3">How to fix</h3>
                {mutation.data.checks
                  .filter((c) => !c.passed && c.howToFix)
                  .map((c) => (
                    <div key={c.name} className="mb-4 pb-4 border-b border-border last:border-0 last:mb-0 last:pb-0">
                      <div className="font-medium mb-1">
                        [{c.priority.toUpperCase()}] {c.name}
                      </div>
                      <pre className="text-sm text-muted-foreground bg-background p-2 rounded mt-1 whitespace-pre-wrap font-mono">
                        {c.howToFix}
                      </pre>
                    </div>
                  ))}
              </div>
            )}
          </div>
        )}
      </div>
    </div>
  );
}
