import { describe, expect, test } from "bun:test";

import { detectLocale, reconcileWithServer, resolveInitialLocale, toLocale } from "@/i18n/locale";

describe("detectLocale：按浏览器语言判定", () => {
  test("繁体浏览器用繁体，简体浏览器默认英文", () => {
    expect(detectLocale(["zh-TW", "en"])).toBe("zh-TW");
    expect(detectLocale(["zh-Hant"])).toBe("zh-TW");
    expect(detectLocale(["zh-HK"])).toBe("zh-TW");
    expect(detectLocale(["zh-CN"])).toBe("en-US");
    expect(detectLocale(["zh"])).toBe("en-US");
    expect(detectLocale(["en-US", "zh"])).toBe("en-US");
  });

  test("没有 zh* 一律英文", () => {
    expect(detectLocale(["en-US", "en"])).toBe("en-US");
    expect(detectLocale(["ja-JP", "ja"])).toBe("en-US");
    expect(detectLocale([])).toBe("en-US");
  });
});

describe("resolveInitialLocale：启动时的语言", () => {
  test("本地有手动选择时用它", () => {
    expect(resolveInitialLocale("en-US", ["zh-CN"])).toBe("en-US");
    expect(resolveInitialLocale("zh-CN", ["en-US"])).toBe("zh-CN");
  });

  test("本地没有或值不合法时按浏览器判定，简体中文浏览器也默认英文", () => {
    expect(resolveInitialLocale(null, ["zh-CN"])).toBe("en-US");
    expect(resolveInitialLocale(null, ["zh-TW"])).toBe("zh-TW");
    expect(resolveInitialLocale("fr-FR", ["en-US"])).toBe("en-US");
  });
});

describe("reconcileWithServer：登录后和账号里的语言对账", () => {
  test("账号有值：以账号为准，并写回本地", () => {
    expect(reconcileWithServer("en-US", null)).toEqual({ use: "en-US", save: true, push: null });
    expect(reconcileWithServer("en-US", "zh-CN")).toEqual({ use: "en-US", save: true, push: null });
  });

  test("账号为空、本地有手动选择：把本地选择推到账号", () => {
    expect(reconcileWithServer("", "zh-CN")).toEqual({ use: null, save: false, push: "zh-CN" });
  });

  test("两边都为空：保持检测结果，什么都不写", () => {
    expect(reconcileWithServer("", null)).toEqual({ use: null, save: false, push: null });
  });

  test("账号里的值不认识（比如以后删掉的语言）：当作空处理", () => {
    expect(reconcileWithServer("ja-JP", "en-US")).toEqual({
      use: null,
      save: false,
      push: "en-US",
    });
  });
});

test("toLocale 只接受支持的语言", () => {
  expect(toLocale("zh-CN")).toBe("zh-CN");
  expect(toLocale("en-US")).toBe("en-US");
  expect(toLocale("en")).toBeNull();
  expect(toLocale(null)).toBeNull();
});
