import { describe, expect, it, vi } from "vitest";

// The board reads the snapshot from the store; the helpers under test do not.
vi.mock("../store", () => ({ snap: { value: null } }));

import { cellClass, cellWords, side } from "../board";

describe("the board", () => {
  it("is the smallest square that holds every formula", () => {
    expect(side(61)).toBe(8);
    expect(side(64)).toBe(8);
    expect(side(65)).toBe(9);
    expect(side(0)).toBe(1);
  });

  it("lights a cell by its level, and marks trouble and set-aside cells", () => {
    expect(cellClass({ status: "new", level: 0 })).toBe("l0");
    expect(cellClass({ status: "learning", level: 2 })).toBe("l2");
    expect(cellClass({ status: "known", level: 4 })).toBe("l4");
    expect(cellClass({ status: "trouble", level: 1 })).toBe("trouble");
    expect(cellClass({ status: "aside", level: 3 })).toBe("aside");
  });

  it("says what the light means", () => {
    expect(cellWords({ status: "new", level: 0 })).toBe("not started");
    expect(cellWords({ status: "known", level: 4 })).toBe("solid");
    expect(cellWords({ status: "trouble", level: 1 })).toBe("needs work");
  });
});
