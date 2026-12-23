package storage

import (
	"context"
	"crypto/rand"
	"io"
	"io/fs"
	"os"
	"path"
	"strconv"
	"strings"
	"time"
)

// startUploadSession 每个上传任务独占一个目录，多个实例可以共享同一份分片。
func (s *localStorage) startUploadSession(ctx context.Context, request startUploadSessionRequest) (*uploadSession, error) {
	if !validLocalPath(request.key) {
		return nil, errInvalidObjectKey
	}
	if request.size < 0 || request.chunkSize <= 0 {
		return nil, errInvalidUploadSession
	}
	root, err := s.openRoot()
	if err != nil {
		return nil, err
	}
	defer root.Close()
	if err = root.MkdirAll(".parts", 0700); err != nil {
		return nil, err
	}
	id := rand.Text()
	if err = root.Mkdir(".parts/"+id, 0700); err != nil {
		return nil, err
	}
	return &uploadSession{
		provider:    ProviderLocal,
		protocol:    uploadProtocolMultipart,
		key:         request.key,
		providerKey: path.Join(s.prefix, request.key),
		sessionID:   id,
		size:        request.size,
		chunkSize:   request.chunkSize,
		createdAt:   time.Now(),
	}, nil
}

func (s *localStorage) partDir(session uploadSession) (string, error) {
	if session.provider != ProviderLocal || session.chunkSize <= 0 || !validLocalPath(session.key) ||
		!validLocalPath(session.sessionID) || strings.Contains(session.sessionID, "/") {
		return "", errInvalidUploadSession
	}
	return ".parts/" + session.sessionID, nil
}

func (s *localStorage) validPart(session uploadSession, index int, size int64) bool {
	if index <= 0 || size <= 0 || size > session.chunkSize {
		return false
	}
	if session.size == 0 {
		return true
	}
	if int64(index-1) > (session.size-1)/session.chunkSize {
		return false
	}
	remaining := session.size - int64(index-1)*session.chunkSize
	return size == min(remaining, session.chunkSize)
}

// uploadChunk 同一分片重传时，只有完整写入后才替换旧分片。
func (s *localStorage) uploadChunk(ctx context.Context, request uploadChunkRequest) (*uploadedChunk, error) {
	dir, err := s.partDir(request.session)
	if err != nil {
		return nil, err
	}
	if !s.validPart(request.session, request.index, request.size) {
		return nil, errInvalidUploadChunk
	}
	root, err := s.openRoot()
	if err != nil {
		return nil, err
	}
	defer root.Close()
	err = s.writeFile(root, path.Join(dir, strconv.Itoa(request.index)), func(file *os.File) error {
		size, err := io.Copy(file, io.LimitReader(request.body, request.size+1))
		if err != nil {
			return err
		}
		if size != request.size {
			return errInvalidUploadChunk
		}
		return checkContext(ctx)
	})
	if err != nil {
		return nil, err
	}
	return &uploadedChunk{index: request.index, offset: request.offset, size: request.size}, nil
}

// getUploadStatus 只统计已完成写入的分片。
func (s *localStorage) getUploadStatus(ctx context.Context, session uploadSession) (*uploadStatus, error) {
	dir, err := s.partDir(session)
	if err != nil {
		return nil, err
	}
	root, err := s.openRoot()
	if err != nil {
		return nil, err
	}
	defer root.Close()
	entries, err := fs.ReadDir(root.FS(), dir)
	if err != nil {
		return nil, err
	}
	status := &uploadStatus{session: session}
	for _, entry := range entries {
		if err = checkContext(ctx); err != nil {
			return nil, err
		}
		index, err := strconv.Atoi(entry.Name())
		if err != nil || !entry.Type().IsRegular() {
			continue
		}
		info, err := entry.Info()
		if err != nil {
			return nil, err
		}
		if !s.validPart(session, index, info.Size()) {
			return nil, errInvalidUploadChunk
		}
		status.uploadedChunks = append(status.uploadedChunks, uploadedChunk{index: index, size: info.Size()})
		status.committedBytes += info.Size()
	}
	return status, nil
}

// completeUpload 校验分片连续性和总大小，按序合并后再发布文件。
func (s *localStorage) completeUpload(ctx context.Context, request completeUploadRequest) (*ObjectInfo, error) {
	session := request.session
	dir, err := s.partDir(session)
	if err != nil {
		return nil, err
	}
	var total int64
	for i, chunk := range request.chunks {
		if chunk.index != i+1 || (i < len(request.chunks)-1 && chunk.size != session.chunkSize) {
			return nil, errInvalidCompleteUpload
		}
		total += chunk.size
	}
	if total == 0 || (session.size > 0 && total != session.size) {
		return nil, errInvalidCompleteUpload
	}
	root, err := s.openRoot()
	if err != nil {
		return nil, err
	}
	defer root.Close()
	if err = root.MkdirAll(path.Dir(session.key), 0750); err != nil {
		return nil, err
	}
	err = s.writeFile(root, session.key, func(file *os.File) error {
		for _, chunk := range request.chunks {
			if err := checkContext(ctx); err != nil {
				return err
			}
			part, err := root.Open(path.Join(dir, strconv.Itoa(chunk.index)))
			if err != nil {
				return err
			}
			size, err := io.Copy(file, part)
			part.Close()
			if err != nil {
				return err
			}
			if size != chunk.size {
				return errInvalidUploadChunk
			}
		}
		return checkContext(ctx)
	})
	if err != nil {
		return nil, err
	}
	_ = root.RemoveAll(dir)
	return s.objectInfo(root, session.key)
}

// abortUpload 仅清理当前任务，保留同名文件的其他上传任务。
func (s *localStorage) abortUpload(ctx context.Context, session uploadSession) error {
	dir, err := s.partDir(session)
	if err != nil {
		return err
	}
	root, err := s.openRoot()
	if err != nil {
		return err
	}
	defer root.Close()
	return root.RemoveAll(dir)
}
