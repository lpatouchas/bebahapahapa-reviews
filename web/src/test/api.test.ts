import { describe, expect, it, vi } from "vitest";

import { ApiError, apiFetch } from "@/lib/api";
import { writeSession } from "@/lib/token";

describe("apiFetch", () => {
  it("attaches the bearer token for authenticated requests", async () => {
    writeSession({
      accessToken: "tok-123",
      expiresAt: new Date(Date.now() + 60_000).toISOString(),
      user: { id: "u-1", username: "alice", display_name: "Alice" },
    });
    const fetchMock = vi.fn().mockResolvedValue(
      new Response(JSON.stringify({ ok: true }), {
        status: 200,
        headers: { "Content-Type": "application/json" },
      }),
    );
    vi.stubGlobal("fetch", fetchMock);

    const result = await apiFetch<{ ok: boolean }>("/api/v1/reviews");
    expect(result).toEqual({ ok: true });
    const [, init] = fetchMock.mock.calls[0];
    expect(init.headers).toMatchObject({ Authorization: "Bearer tok-123" });
  });

  it("throws ApiError with parsed details on 4xx", async () => {
    vi.stubGlobal(
      "fetch",
      vi.fn().mockResolvedValue(
        new Response(
          JSON.stringify({
            code: "VALIDATION_ERROR",
            message: "bad input",
            details: [{ field: "email", message: "required" }],
          }),
          {
            status: 422,
            headers: { "Content-Type": "application/json" },
          },
        ),
      ),
    );

    await expect(
      apiFetch("/auth/signup", { method: "POST", auth: false, json: {} }),
    ).rejects.toMatchObject({
      status: 422,
      code: "VALIDATION_ERROR",
      message: "bad input",
    });
  });

  it("clamps query params and returns undefined on 204", async () => {
    const fetchMock = vi.fn().mockResolvedValue(new Response(null, { status: 204 }));
    vi.stubGlobal("fetch", fetchMock);

    const result = await apiFetch("/api/v1/reviews/abc", {
      method: "DELETE",
      query: { keep: "yes", drop: undefined, blank: "", numeric: 7 },
    });
    expect(result).toBeUndefined();
    const url = fetchMock.mock.calls[0][0] as string;
    expect(url).toContain("keep=yes");
    expect(url).toContain("numeric=7");
    expect(url).not.toContain("drop=");
    expect(url).not.toContain("blank=");
  });

  it("classifies non-Error rejections gracefully", async () => {
    vi.stubGlobal(
      "fetch",
      vi.fn().mockResolvedValue(
        new Response("not json", {
          status: 500,
          headers: { "Content-Type": "text/plain" },
        }),
      ),
    );

    const err = await apiFetch("/api/v1/reviews", { auth: false }).catch((e) => e);
    expect(err).toBeInstanceOf(ApiError);
    expect((err as ApiError).status).toBe(500);
  });
});
