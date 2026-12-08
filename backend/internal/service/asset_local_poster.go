package service

import (
	"bytes"
	"context"
	"io"
	"os"
	"time"

	"go.uber.org/zap"

	"lemon/internal/pkg/errcode"
	"lemon/internal/pkg/logger"
	"lemon/internal/pkg/videoframe"
	"lemon/internal/storage"
)

// 本地首帧封面：没有云处理服务、或存储不被云处理支持（如 AWS S3）时，
// 后端用 ffmpeg 抽视频首帧当封面，兼容任意存储。封面以 <key>.poster.jpg 写回同一存储做缓存，
// 之后请求直接命中缓存对象，不再重复抽帧。
const (
	posterSuffix      = ".poster.jpg"
	posterSpoolMax    = 512 << 20 // 抽帧前落临时文件的视频字节上限
	posterMaxEdge     = 1280      // 封面长边上限（只缩小不放大）
	posterCacheMaxAge = 24 * time.Hour
)

// SetPosterExtractor 注入本地抽帧器（ffmpeg）；为 nil 或环境没装 ffmpeg 时封面回退 404。
func (s *AssetService) SetPosterExtractor(e *videoframe.Extractor) { s.posterFrames = e }

// localPoster 返回视频首帧封面：先查同存储里的缓存对象，没有就抽帧生成并写回，最后内联返回 JPEG。
func (s *AssetService) localPoster(ctx context.Context, h *storage.Handle, key string) (*FileTarget, error) {
	posterKey := key + posterSuffix
	// 缓存优先：封面已生成过就直接返回，不依赖 ffmpeg 是否可用
	if rc, err := h.Storage.Open(ctx, posterKey); err == nil {
		return &FileTarget{Inline: rc, ContentType: "image/jpeg", MaxAge: posterCacheMaxAge}, nil
	}
	if s.posterFrames == nil || !s.posterFrames.Available() {
		return nil, errcode.ErrAssetNotFound
	}
	v, err, _ := s.posterGroup.Do(posterKey, func() (any, error) {
		return s.buildPoster(ctx, h, key, posterKey)
	})
	if err != nil {
		return nil, err
	}
	jpeg := v.([]byte)
	return &FileTarget{Inline: io.NopCloser(bytes.NewReader(jpeg)), ContentType: "image/jpeg", MaxAge: posterCacheMaxAge}, nil
}

// buildPoster 把视频落到临时文件再抽首帧（本地/对象存储统一走 Open 字节流），并把封面写回存储缓存。
func (s *AssetService) buildPoster(ctx context.Context, h *storage.Handle, key, posterKey string) ([]byte, error) {
	rc, err := h.Storage.Open(ctx, key)
	if err != nil {
		return nil, errcode.ErrAssetNotFound
	}
	defer rc.Close()
	tmp, err := os.CreateTemp("", "lemon-poster-*.mp4")
	if err != nil {
		return nil, errcode.ErrAssetNotFound
	}
	defer os.Remove(tmp.Name())
	if _, err = io.Copy(tmp, io.LimitReader(rc, posterSpoolMax)); err != nil {
		tmp.Close()
		return nil, errcode.ErrAssetNotFound
	}
	tmp.Close()
	opts := videoframe.FrameOpts{Format: videoframe.JPEG, MaxEdge: posterMaxEdge}
	jpeg, err := s.posterFrames.Frame(ctx, tmp.Name(), 0.1, opts)
	if err != nil {
		// 极短视频 0.1s 可能越界，退回 0s 首帧
		jpeg, err = s.posterFrames.Frame(ctx, tmp.Name(), 0, opts)
		if err != nil {
			logger.Warn("本地生成视频封面失败", zap.String("key", key), zap.Error(err))
			return nil, errcode.ErrAssetNotFound
		}
	}
	if err := h.Storage.Put(ctx, posterKey, bytes.NewReader(jpeg), int64(len(jpeg)), "image/jpeg"); err != nil {
		logger.Warn("视频封面写回缓存失败（不影响本次返回）", zap.String("key", key), zap.Error(err))
	}
	return jpeg, nil
}
