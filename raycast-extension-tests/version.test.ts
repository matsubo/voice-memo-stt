import { describe, expect, test } from "bun:test";
import { VmtError } from "../raycast-extension/src/errors";
import {
  checkVmt,
  MIN_VMT_VERSION,
  type Probe,
} from "../raycast-extension/src/version";

// Help text as vmt prints it for `vmt transcribe --help`, trimmed to the flags.
const HELP_WITH_OVERWRITE = [
  "Flags:",
  "  -h, --help        help for transcribe",
  "      --overwrite   allow transcribing an already transcribed recording again",
  "  -y, --yes         skip the confirmation prompt",
].join("\n");
const HELP_WITHOUT_OVERWRITE = [
  "Flags:",
  "  -h, --help   help for transcribe",
  "  -y, --yes    skip the confirmation prompt",
].join("\n");

/** A vmt that answers each command with the given stdout, or fails (undefined). */
function fakeVmt(
  answers: Record<string, string | undefined>,
): Probe & { calls: string[] } {
  const calls: string[] = [];
  const probe = async (args: string[]) => {
    const command = args.join(" ");
    calls.push(command);
    return answers[command];
  };
  return Object.assign(probe, { calls });
}

function expectRefused(error: VmtError | undefined, message: string): void {
  expect(error).toBeInstanceOf(VmtError);
  expect(error?.message).toBe(message);
  expect(error?.detail).toContain("brew upgrade vmt");
  expect(error?.detail).toContain(MIN_VMT_VERSION);
}

describe("checkVmt with a vmt that reports its version", () => {
  test("refuses one older than the minimum without probing further", async () => {
    const vmt = fakeVmt({
      "--version": "vmt version 0.5.9\n",
      "transcribe --help": HELP_WITH_OVERWRITE,
    });
    expectRefused(await checkVmt(vmt), "vmt 0.5.9 is too old");
    expect(vmt.calls).toEqual(["--version"]);
  });

  test("accepts exactly the minimum", async () => {
    expect(
      await checkVmt(
        fakeVmt({ "--version": `vmt version ${MIN_VMT_VERSION}\n` }),
      ),
    ).toBeUndefined();
  });

  test("accepts newer releases, comparing numerically", async () => {
    expect(
      await checkVmt(fakeVmt({ "--version": "vmt version 0.10.0\n" })),
    ).toBeUndefined();
    expect(
      await checkVmt(fakeVmt({ "--version": "vmt version 1.0.0\n" })),
    ).toBeUndefined();
  });
});

describe("checkVmt with a vmt whose version is unknown", () => {
  // 0.6.0 is the minimum and predates --version, so it is recognized by the
  // --overwrite flag it introduced.
  test("accepts one without --version whose transcribe has --overwrite", async () => {
    const vmt = fakeVmt({
      "--version": undefined,
      "transcribe --help": HELP_WITH_OVERWRITE,
    });
    expect(await checkVmt(vmt)).toBeUndefined();
  });

  test("refuses one without --version whose transcribe lacks --overwrite", async () => {
    const vmt = fakeVmt({
      "--version": undefined,
      "transcribe --help": HELP_WITHOUT_OVERWRITE,
    });
    expectRefused(await checkVmt(vmt), "vmt is too old");
  });

  test("refuses one that cannot show transcribe's help either", async () => {
    expectRefused(await checkVmt(fakeVmt({})), "vmt is too old");
  });

  test("falls back to the flag probe when the version output is unparsable", async () => {
    const dev = fakeVmt({
      "--version": "vmt version dev\n",
      "transcribe --help": HELP_WITH_OVERWRITE,
    });
    expect(await checkVmt(dev)).toBeUndefined();
    expect(dev.calls).toEqual(["--version", "transcribe --help"]);

    const stale = fakeVmt({
      "--version": "something else\n",
      "transcribe --help": HELP_WITHOUT_OVERWRITE,
    });
    expectRefused(await checkVmt(stale), "vmt is too old");
  });
});
