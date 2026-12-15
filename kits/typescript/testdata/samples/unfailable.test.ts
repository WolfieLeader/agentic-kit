// Assertions that cannot fail: each line marked "want" must be reported, and no other line.
import { expect, test } from "vitest";

import { double, port, settings } from "./config.ts";

test("restates the code", () => {
  expect(true).toBe(true); // want: kit(no-unfailable-test)
  expect(port).toBe(8080); // want: kit(no-unfailable-test)
  expect(settings.retries).toStrictEqual(3); // want: kit(no-unfailable-test)
  expect(port).not.toBe(81); // want: kit(no-unfailable-test)
});

test("tests behaviour", () => {
  expect(double(port)).toBe(16_160);
  expect(double(2)).toBe(4);
});
