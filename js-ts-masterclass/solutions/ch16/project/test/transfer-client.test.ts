import { describe, expect, it, vi } from "vitest";
import { fetchTransfer } from "../src/transfer-client.js";

describe("transfer client boundary", () => {
  it("validates unknown JSON and keeps bigint-compatible amounts as strings", async () => {
    const fetcher = vi.fn<typeof fetch>().mockResolvedValue(
      new Response(
        JSON.stringify({
          transferId: "tr-4",
          amountMinor: "9007199254740993",
          currency: "USD",
        }),
        {
          status: 200,
        },
      ),
    );
    await expect(
      fetchTransfer(
        fetcher,
        new URL("https://api.example.test/transfers/tr-4"),
      ),
    ).resolves.toEqual({
      transferId: "tr-4",
      amountMinor: "9007199254740993",
      currency: "USD",
    });
  });

  it("rejects a response with an invalid currency", async () => {
    const fetcher = vi.fn<typeof fetch>().mockResolvedValue(
      new Response(
        JSON.stringify({
          transferId: "tr-4",
          amountMinor: "10",
          currency: "CAD",
        }),
        {
          status: 200,
        },
      ),
    );
    await expect(
      fetchTransfer(
        fetcher,
        new URL("https://api.example.test/transfers/tr-4"),
      ),
    ).rejects.toThrow(/Invalid transfer response/);
  });
});
