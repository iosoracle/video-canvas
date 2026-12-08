import { describe, expect, test } from "bun:test";
import { renderToStaticMarkup } from "react-dom/server";

import { Logo } from "@/components/brand/logo";

const count = (html: string, needle: string) => html.split(needle).length - 1;

describe("Logo「Lemon」", () => {
  test("柠檬果形一条路径，播放键用 evenodd 镂空，果肉用品牌 token", () => {
    const out = renderToStaticMarkup(<Logo size={32} />);
    expect(out).toContain('data-slot="logo"');
    expect(count(out, "<path")).toBe(1);
    expect(out).toContain('fill-rule="evenodd"');
    expect(out).toContain("var(--beam)");
    expect(out).not.toContain("<rect");
  });

  test("bright 用永远偏亮的果肉色（登录页舞台这类永远偏暗的底）", () => {
    expect(renderToStaticMarkup(<Logo bright />)).toContain("var(--beam-bright)");
  });

  test("mono 跟随文字色：空状态要淡色的单色果形", () => {
    const out = renderToStaticMarkup(<Logo mono />);
    expect(out).toContain('fill="currentColor"');
    expect(out).not.toContain("var(--beam)");
  });

  test("animated 拆成光晕、果肉两层，供加载动画分别驱动", () => {
    const out = renderToStaticMarkup(<Logo size={44} animated />);
    for (const part of ["glow", "lemon"]) {
      expect(out).toContain(`data-part="${part}"`);
    }
    expect(out).toContain('data-slot="logo"');
    expect(out).toContain("logo-anim");
  });

  test("animated 每层外面再包一层：退场动画放外层，内层的呼吸循环不被打断，退场不会跳回原位", () => {
    const out = renderToStaticMarkup(<Logo size={44} animated />);
    for (const part of ["glow", "lemon"]) {
      expect(out).toMatch(new RegExp(`<span[^>]*data-part="${part}"[^>]*><svg`));
    }
  });
});

describe("Wordmark「Lemon」字标", () => {
  test("字母用品牌绿两档、柠檬 o 跟随 beam，播放键镂空", async () => {
    const { Wordmark } = await import("@/components/brand/wordmark");
    const out = renderToStaticMarkup(<Wordmark />);
    expect(out).toContain('data-slot="wordmark"');
    expect(count(out, "<path")).toBe(2);
    expect(out).toContain("fill-lemon-deep");
    expect(out).toContain("dark:fill-lemon");
    expect(out).toContain("fill-beam");
    expect(out).toContain('fill-rule="evenodd"');
  });

  test("bright 恒用亮档绿：登录页舞台这类永远偏暗的底", async () => {
    const { Wordmark } = await import("@/components/brand/wordmark");
    const out = renderToStaticMarkup(<Wordmark bright />);
    expect(out).toContain("fill-lemon");
    expect(out).not.toContain("fill-lemon-deep");
  });
});
