import { afterEach, describe, expect, test } from "bun:test";

import { useComposerStore } from "@/store/composer";
import { useModelsStore } from "@/store/models";

const omniCaps = {
  ops: ["t2v", "i2v", "omni"],
  refs: {
    image: { on: true, max: 10, max_mb: 10 },
    video: { on: true, max: 5, max_mb: 100 },
    audio: { on: true, max: 5, max_mb: 15 },
  },
};
const t2vCaps = {
  ops: ["t2v"],
  refs: {
    image: { on: false, max: 0, max_mb: 0 },
    video: { on: false, max: 0, max_mb: 0 },
    audio: { on: false, max: 0, max_mb: 0 },
  },
};
const setModels = () =>
  useModelsStore.setState({
    byKind: {
      video: {
        status: "ready",
        models: [
          { key: "t2v-model", capabilities: t2vCaps },
          { key: "omni-model", capabilities: omniCaps },
        ],
      },
    } as never,
  });
const addImageRef = () =>
  useComposerStore
    .getState()
    .addRef({ id: "r1", kind: "image", name: "a.png", status: "done", assetId: "247" });

describe("换模型后按已有参考重估生成方式", () => {
  afterEach(() => {
    useModelsStore.setState({ byKind: {} });
    useComposerStore.setState({ refs: [], paramsByModel: {}, modelByMode: {} });
  });

  test("先加图片再切全能模型：自动切到全能参考，不再报文生视频不收图片", () => {
    setModels();
    addImageRef();
    useComposerStore.getState().setModel("video", "omni-model");
    expect(useComposerStore.getState().paramsByModel["omni-model"]?.op).toBe("omni");
  });

  test("切到纯文生视频模型：不写 op（保持默认，警告由提交校验负责）", () => {
    setModels();
    addImageRef();
    useComposerStore.getState().setModel("video", "t2v-model");
    expect(useComposerStore.getState().paramsByModel["t2v-model"]?.op).toBeUndefined();
  });

  test("没有参考时换模型：不写 op", () => {
    setModels();
    useComposerStore.getState().setModel("video", "omni-model");
    expect(useComposerStore.getState().paramsByModel["omni-model"]?.op).toBeUndefined();
  });

  test("换模式回到视频模式：同样按已有参考重估", () => {
    setModels();
    addImageRef();
    useComposerStore.getState().setModel("video", "omni-model");
    useComposerStore.getState().setMode("image");
    useComposerStore.getState().setMode("video");
    expect(useComposerStore.getState().paramsByModel["omni-model"]?.op).toBe("omni");
  });
});
