import type { SVGProps } from "react";

import { cn } from "@/lib/utils";

/**
 * Lemon 的柠檬果形，48×48 坐标：外轮廓加播放键镂空，一条 path 用 evenodd 挖洞。
 * 轮廓从品牌字标（docs/assets/brand/logo-light.svg）里的「o」提取而来，
 * 要调形状请重新从字标提取，不要手改 path。
 */
const LEMON =
  "M25.91 3.29L33.1 3.15L33.4 3.44L35.75 3.44L36.04 3.73L37.8 3.73L38.1 4.03L39.27 4.03L39.57 4.32L42.21 4.62L42.94 5.06L42.94 5.64L43.24 5.94L43.24 7.11L43.53 7.41L43.53 8.58L43.83 8.87L43.83 10.34L44.12 10.64L44.12 12.69L44.41 12.99L44.41 16.22L44.71 16.51L44.71 18.27L45 18.57L44.71 18.86L44.71 20.33L44.41 20.62L44.41 23.27L44.12 23.56L43.83 26.5L43.24 27.67L42.94 29.43L42.06 30.9L42.06 31.49L41.48 32.08L40.89 33.55L40.3 34.13L39.71 35.31L36.92 38.39L36.63 38.39L35.45 39.57L34.28 40.15L33.4 41.03L29.87 42.8L29.29 42.8L28.99 43.09L28.41 43.09L27.23 43.68L26.06 43.68L25.76 43.97L24.59 43.97L24.29 44.27L22.53 44.27L22.24 44.56L19.3 44.56L19.01 44.85L18.13 44.85L17.83 44.56L17.24 44.85L16.95 44.56L14.31 44.56L14.01 44.27L11.96 44.27L11.66 43.97L9.9 43.97L9.61 43.68L8.43 43.68L8.14 43.38L6.97 43.38L6.67 43.09L5.5 43.09L4.76 42.06L4.76 40.89L4.47 40.59L4.47 39.71L4.17 39.42L4.17 37.95L3.88 37.66L3.88 35.9L3.59 35.6L3.59 32.96L3.29 32.66L3.29 31.49L3 31.2L3 27.38L3.29 27.08L3.29 26.2L3.59 25.91L3.59 23.85L3.88 23.56L3.88 22.09L4.17 21.8L4.17 20.92L4.47 20.62L4.76 19.15L5.06 18.86L5.06 18.27L5.64 17.39L5.64 16.8L6.82 14.45L9.17 11.52L9.17 11.22L11.37 9.02L11.66 9.02L12.84 7.85L13.13 7.85L14.6 6.67L18.13 4.91L19.59 4.62L19.89 4.32L21.94 4.03L22.24 3.73L23.41 3.73L23.71 3.44L25.76 3.44ZM18.86 13.57L19.01 13.43L21.36 15.19L22.24 15.48L22.83 16.07L24.29 16.66L25.76 17.83L28.11 19.01L28.7 19.59L30.46 20.48L31.93 21.65L33.4 22.24L35.6 23.85L34.87 24.59L33.99 24.88L32.52 26.06L31.05 26.64L29.58 27.82L27.23 28.99L25.76 30.17L24.88 30.46L24.29 31.05L21.94 32.22L19.01 34.28L18.86 13.87Z";

type LogoProps = Omit<SVGProps<SVGSVGElement>, "viewBox" | "width" | "height"> & {
  size?: number;
  bright?: boolean;
  animated?: boolean;
  mono?: boolean;
};

/**
 * 「Lemon」的 Logo：一颗柠檬果，中间镂空一个播放键，洞会透出所在界面的底色。
 * 果肉用品牌 token（--beam 柠檬黄），深浅主题各取一档，
 * 压在视频上的场景传 bright 用永远偏亮的那一档；空状态传 mono 跟随文字色做单色淡果。
 * @param size 边长（px）
 * @param bright 果肉用 beam-bright：登录页舞台这类永远偏暗的底
 * @param mono 单色：果肉用 currentColor，供空状态这类要淡色果形的场景
 * @param animated 拆成光晕、果肉两层叠放，供加载层的「结果 · 呼吸 · 散开」
 *   分别做 transform 动画（index.css 的 logo-anim-*）；每层外面的 span 管退场，里面的 svg 管进场和呼吸循环，
 *   两层的 transform 叠加，退场从循环当时的位置接着走
 */
export function Logo({
  size = 32,
  bright = false,
  animated = false,
  mono = false,
  className,
  ...props
}: LogoProps) {
  const fill = mono ? "currentColor" : bright ? "var(--beam-bright)" : "var(--beam)";

  if (animated) {
    const layer = "absolute inset-0 size-full overflow-visible";
    return (
      <span
        aria-hidden="true"
        data-slot="logo"
        className={cn("logo-anim relative inline-block shrink-0", className)}
        style={{ width: size, height: size }}
      >
        <span data-part="glow" className={layer}>
          <svg viewBox="0 0 48 48" className={cn(layer, "blur-[6px]")}>
            <path d={LEMON} fillRule="evenodd" fill={fill} />
          </svg>
        </span>
        <span data-part="lemon" className={layer}>
          <svg viewBox="0 0 48 48" className={layer}>
            <path d={LEMON} fillRule="evenodd" fill={fill} />
          </svg>
        </span>
      </span>
    );
  }

  return (
    <svg
      viewBox="0 0 48 48"
      width={size}
      height={size}
      aria-hidden="true"
      data-slot="logo"
      className={cn("shrink-0", className)}
      {...props}
    >
      <path d={LEMON} fillRule="evenodd" fill={fill} />
    </svg>
  );
}
