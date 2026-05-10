import { Link } from "react-router-dom";

import { Button } from "@/components/ui/button";

export function NotFoundPage() {
  return (
    <div className="flex min-h-[60vh] flex-col items-center justify-center gap-4 text-center">
      <span className="text-6xl">🤔</span>
      <h1 className="text-3xl font-bold">Page not found</h1>
      <p className="text-sm text-muted-foreground">
        This route does not exist (or maybe you need to log in).
      </p>
      <Button asChild>
        <Link to="/reviews">Take me home</Link>
      </Button>
    </div>
  );
}
