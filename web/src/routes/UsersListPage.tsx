import { useQuery } from "@tanstack/react-query";
import { Users } from "lucide-react";
import { Link, useSearchParams } from "react-router-dom";

import { EmptyState } from "@/components/EmptyState";
import { ErrorBanner } from "@/components/ErrorBanner";
import { PaginationControls } from "@/components/PaginationControls";
import { Card, CardContent } from "@/components/ui/card";
import { fetchUsers, queryKeys } from "@/lib/queries";

const PER_PAGE = 12;

export function UsersListPage() {
  const [params, setParams] = useSearchParams();
  const page = Math.max(1, Number(params.get("page") ?? "1") || 1);

  const query = useQuery({
    queryKey: queryKeys.users({ page, perPage: PER_PAGE }),
    queryFn: () => fetchUsers({ page, perPage: PER_PAGE }),
  });

  return (
    <div className="flex flex-col gap-6">
      <header>
        <h1 className="text-3xl font-bold tracking-tight">Reviewers</h1>
        <p className="text-sm text-muted-foreground">
          People sharing reviews on the platform.
        </p>
      </header>

      {query.isError ? <ErrorBanner error={query.error} /> : null}

      {query.isLoading ? (
        <div className="grid gap-3 sm:grid-cols-2 lg:grid-cols-3">
          {Array.from({ length: 6 }).map((_, idx) => (
            <div
              key={idx}
              className="h-24 animate-pulse rounded-3xl border border-border/50 bg-card/40"
            />
          ))}
        </div>
      ) : query.data && query.data.items.length > 0 ? (
        <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
          {query.data.items.map((user) => (
            <Link key={user.id} to={`/users/${user.id}`}>
              <Card className="h-full transition-transform hover:-translate-y-0.5">
                <CardContent className="flex items-center gap-3 p-5">
                  <div className="flex h-12 w-12 items-center justify-center rounded-full bg-primary/15 text-primary">
                    <Users size={20} />
                  </div>
                  <div className="flex flex-col">
                    <span className="font-semibold">{user.display_name}</span>
                    <span className="text-xs text-muted-foreground">@{user.username}</span>
                  </div>
                </CardContent>
              </Card>
            </Link>
          ))}
        </div>
      ) : (
        <EmptyState title="No users yet" description="Invite a friend to get started." />
      )}

      {query.data ? (
        <PaginationControls
          page={query.data.page}
          totalPages={query.data.total_pages}
          onPageChange={(next) => {
            const search = new URLSearchParams(params);
            search.set("page", String(next));
            setParams(search, { replace: true });
          }}
        />
      ) : null}
    </div>
  );
}
