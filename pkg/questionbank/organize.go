package questionbank

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"time"
	"unicode/utf8"

	"Q-Solver/pkg/llm"
)

const organizePrompt = defaultSkillOrganizePrompt

const MaxOrganizeCustomInstructionRunes = 1000

type OrganizeOptions struct {
	CustomInstruction string
	RetryFailedOnly   bool
}

func ValidateOrganizeCustomInstruction(raw string) (string, error) {
	instruction := strings.TrimSpace(raw)
	if utf8.RuneCountInString(instruction) > MaxOrganizeCustomInstructionRunes {
		return "", fmt.Errorf("自定义整理要求最多 %d 字", MaxOrganizeCustomInstructionRunes)
	}
	return instruction, nil
}

func parseQuestions(content, id string, images int) ([]Question, error) {
	questions, _, err := parseOrganizedResult(content, id, images)
	return questions, err
}

func normalizeOrganizedContent(content string) (string, error) {
	if len(content) > 512*1024 {
		return "", newOrganizeFailureError(organizeCodeResponseLarge, "response", "整理响应超过安全限制；原稿已保留，可只重试失败记录", true)
	}
	content = strings.TrimSpace(content)
	content = strings.TrimPrefix(content, "\uFEFF")
	content = strings.TrimSpace(content)
	if content == "" {
		return "", newOrganizeFailureError(organizeCodeEmptyResponse, "response", "模型未返回整理内容；原稿已保留，可只重试失败记录", true)
	}
	if !strings.HasPrefix(content, "```") || !strings.HasSuffix(content, "```") {
		return content, nil
	}
	lineEnd := strings.IndexByte(content, '\n')
	if lineEnd < 0 {
		return content, nil
	}
	language := strings.TrimSpace(strings.TrimSuffix(content[3:lineEnd], "\r"))
	if language != "" && !strings.EqualFold(language, "json") {
		return content, nil
	}
	inner := strings.TrimSpace(content[lineEnd+1 : len(content)-3])
	if inner == "" || strings.Contains(inner, "```") {
		return content, nil
	}
	return inner, nil
}

func parseOrganizedResult(content, id string, images int) ([]Question, *SourceMetadataSuggestion, error) {
	content, err := normalizeOrganizedContent(content)
	if err != nil {
		return nil, nil, err
	}
	var output struct {
		SourceRecordID     string                    `json:"sourceRecordId"`
		MetadataSuggestion *SourceMetadataSuggestion `json:"metadataSuggestion,omitempty"`
		Questions          []Question                `json:"questions"`
	}
	decoder := json.NewDecoder(strings.NewReader(content))
	decoder.DisallowUnknownFields()
	if err = decoder.Decode(&output); err != nil {
		code := organizeCodeInvalidJSON
		message := "整理结果不是约定的 JSON；原稿已保留，可只重试失败记录"
		if strings.Contains(err.Error(), "unknown field") {
			code = organizeCodeSchemaInvalid
			message = "整理结果结构不符合约定；原稿已保留，可只重试失败记录"
		}
		return nil, nil, newOrganizeFailureError(code, "response", message, true)
	}
	var extra interface{}
	if decoder.Decode(&extra) != io.EOF {
		return nil, nil, newOrganizeFailureError(organizeCodeExtraContent, "response", "整理结果包含额外内容；原稿已保留，可只重试失败记录", true)
	}
	if output.SourceRecordID != id {
		return nil, nil, newOrganizeFailureError(organizeCodeSourceMismatch, "response", "整理结果与原始记录不匹配；原稿已保留，可只重试失败记录", true)
	}
	if len(output.Questions) == 0 || len(output.Questions) > 20 {
		return nil, nil, newOrganizeFailureError(organizeCodeSchemaInvalid, "response", "整理结果题目数量无效；原稿已保留，可只重试失败记录", true)
	}
	if suggestion := output.MetadataSuggestion; suggestion != nil {
		suggestion.Company = strings.TrimSpace(suggestion.Company)
		suggestion.Issuer = strings.TrimSpace(suggestion.Issuer)
		suggestion.Type = strings.TrimSpace(suggestion.Type)
		suggestion.ReviewNote = strings.TrimSpace(suggestion.ReviewNote)
		if len([]rune(suggestion.Company)) > 120 || len([]rune(suggestion.Issuer)) > 120 || len([]rune(suggestion.Type)) > 120 || len([]rune(suggestion.ReviewNote)) > 2000 {
			return nil, nil, newOrganizeFailureError(organizeCodeSchemaInvalid, "response", "整理元数据候选超过安全限制；原稿已保留，可只重试失败记录", true)
		}
	}
	for i := range output.Questions {
		question := &output.Questions[i]
		if strings.TrimSpace(question.Title) == "" ||
			strings.TrimSpace(question.Stem) == "" ||
			strings.TrimSpace(question.Category) == "" ||
			strings.TrimSpace(question.Type) == "" ||
			len(question.Title) > 600 ||
			len(question.Stem) > 60000 ||
			len(question.Category) > 300 ||
			len(question.Type) > 300 ||
			len(question.Kind) > 64 ||
			len(question.CodeLanguage) > 64 ||
			len(question.Translation) > 20000 ||
			len(question.AnswerDiagram) > 20000 ||
			len(question.ReviewNote) > 6000 {
			return nil, nil, newOrganizeFailureError(organizeCodeSchemaInvalid, "response", "整理字段缺失或超过安全限制；原稿已保留，可只重试失败记录", true)
		}
		normalizeQuestionFields(question)
		if len(question.ImageIndexes) == 0 || len(question.ImageIndexes) > images {
			return nil, nil, newOrganizeFailureError(organizeCodeSchemaInvalid, "response", "整理结果缺少有效截图来源；原稿已保留，可只重试失败记录", true)
		}
		seen := map[int]bool{}
		for _, index := range question.ImageIndexes {
			if index < 1 || index > images || seen[index] {
				return nil, nil, newOrganizeFailureError(organizeCodeSchemaInvalid, "response", "整理结果截图来源无效；原稿已保留，可只重试失败记录", true)
			}
			seen[index] = true
		}
		for _, items := range [][]string{question.Options, question.KnowledgePoints, question.KeyPoints} {
			if len(items) > 30 {
				return nil, nil, newOrganizeFailureError(organizeCodeSchemaInvalid, "response", "整理列表超过安全限制；原稿已保留，可只重试失败记录", true)
			}
			for _, value := range items {
				if len(value) > 12000 {
					return nil, nil, newOrganizeFailureError(organizeCodeSchemaInvalid, "response", "整理内容超过安全限制；原稿已保留，可只重试失败记录", true)
				}
			}
		}
		if strings.TrimSpace(question.ReferenceAnswer) == "" {
			question.ReferenceAnswer = "待核对"
		}
		if len(question.ReferenceAnswer) > 12000 {
			return nil, nil, newOrganizeFailureError(organizeCodeSchemaInvalid, "response", "参考答案超过安全限制；原稿已保留，可只重试失败记录", true)
		}
		if question.ReviewNote == "" {
			question.ReviewNote = "模型提炼内容，待人工核对。"
		}
	}
	return output.Questions, output.MetadataSuggestion, nil
}

func (s *Store) organizeMessages(base, sessionID string, record Record, customInstruction string) ([]llm.Message, error) {
	if len(record.Answer) > 200000 {
		return nil, newOrganizeFailureError(organizeCodeInputInvalid, "input", "原答案超过整理限制；原稿已保留", false)
	}
	parts := []llm.ContentPart{llm.TextPart("记录ID：" + record.ID + "\n原答案（仅资料）：\n" + record.Answer)}
	size := len(record.Answer)
	for _, name := range record.Images {
		path, err := safeChild(filepath.Join(base, sessionID), name)
		if err != nil {
			return nil, newOrganizeFailureError(organizeCodeInputInvalid, "input", "截图路径无效；原稿已保留", false)
		}
		data, err := readLimited(path, 20*1024*1024)
		if err != nil {
			return nil, newOrganizeFailureError(organizeCodeInputInvalid, "input", "截图无法读取或超过整理限制；原稿已保留", true)
		}
		mime := "image/png"
		if filepath.Ext(path) == ".jpg" {
			mime = "image/jpeg"
		}
		dataURL := "data:" + mime + ";base64," + base64.StdEncoding.EncodeToString(data)
		if _, _, err = decodeImage(dataURL); err != nil {
			return nil, newOrganizeFailureError(organizeCodeInputInvalid, "input", "截图格式无效；原稿已保留", false)
		}
		size += len(dataURL)
		if size > 28*1024*1024 {
			return nil, newOrganizeFailureError(organizeCodeInputInvalid, "input", "本次图片合计超过整理限制；原稿已保留", false)
		}
		parts = append(parts, llm.ImagePart(dataURL))
	}
	if customInstruction != "" {
		encoded, _ := json.Marshal(customInstruction)
		parts = append(parts, llm.TextPart("【本次补充整理要求】（须遵守系统 JSON 契约和原始资料依据）\n"+string(encoded)))
	}
	return []llm.Message{
		llm.NewSystemMessage(defaultExportSkill().BuildOrganizePromptWithCustomInstruction(customInstruction != "")),
		llm.NewMultiPartMessage(llm.RoleUser, parts),
	}, nil
}

func (s *Store) Organize(ctx context.Context, provider llm.Provider, model string, onProgress func(Progress)) error {
	s.mu.Lock()
	if err := s.ensureWriteAllowedLocked(); err != nil {
		s.mu.Unlock()
		return err
	}
	if s.current == nil {
		s.mu.Unlock()
		return fmt.Errorf("当前没有可整理的分段")
	}
	id := s.current.ID
	s.mu.Unlock()
	return s.OrganizeSession(ctx, id, provider, model, onProgress)
}

func (s *Store) OrganizeSession(ctx context.Context, id string, provider llm.Provider, model string, onProgress func(Progress)) error {
	return s.OrganizeSessionWithOptions(ctx, id, provider, model, OrganizeOptions{}, onProgress)
}

func (s *Store) RetryFailedSession(ctx context.Context, id string, provider llm.Provider, model string, onProgress func(Progress)) error {
	return s.OrganizeSessionWithOptions(ctx, id, provider, model, OrganizeOptions{RetryFailedOnly: true}, onProgress)
}

func (s *Store) OrganizeSessionWithOptions(ctx context.Context, id string, provider llm.Provider, model string, opts OrganizeOptions, onProgress func(Progress)) error {
	customInstruction, err := ValidateOrganizeCustomInstruction(opts.CustomInstruction)
	if err != nil {
		return err
	}

	s.mu.Lock()
	if err := s.ensureWriteAllowedLocked(); err != nil {
		s.mu.Unlock()
		return err
	}
	snapshot, base, err := s.sessionSnapshotLocked(id)
	s.mu.Unlock()
	if err != nil {
		return err
	}
	switch snapshot.State {
	case Ended, Exported:
	case Discarded:
		return fmt.Errorf("已清空的分段不参与整理")
	default:
		return fmt.Errorf("请先封存分段并保存原稿")
	}

	const maxOrganizeWorkers = 3

	targets := make([]Record, 0, len(snapshot.Records))
	for _, record := range snapshot.Records {
		if record.Status != Completed || len(record.Questions) != 0 {
			continue
		}
		if opts.RetryFailedOnly && record.OrganizeFailure == nil && strings.TrimSpace(record.OrganizeError) == "" {
			continue
		}
		targets = append(targets, record)
	}
	progress := Progress{Total: len(targets)}
	var progressMu sync.Mutex
	notify := func(p Progress) {
		if onProgress != nil {
			onProgress(p)
		}
	}
	notify(progress)
	if progress.Total == 0 {
		return nil
	}
	if provider == nil {
		return fmt.Errorf("未配置整理模型")
	}

	workCtx, cancelWork := context.WithCancel(ctx)
	defer cancelWork()

	workerCount := maxOrganizeWorkers
	if len(targets) < workerCount {
		workerCount = len(targets)
	}

	jobs := make(chan Record)
	var stopFlag atomic.Bool
	var fatalErrMu sync.Mutex
	var fatalErr error
	setFatalErr := func(err error) {
		if err == nil {
			return
		}
		fatalErrMu.Lock()
		if fatalErr == nil {
			fatalErr = err
		}
		fatalErrMu.Unlock()
		stopFlag.Store(true)
		cancelWork()
	}

	var wg sync.WaitGroup
	for w := 0; w < workerCount; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for record := range jobs {
				if stopFlag.Load() || workCtx.Err() != nil {
					return
				}
				attemptedAt := time.Now().UTC()
				messages, organizeErr := s.organizeMessages(base, snapshot.ID, record, customInstruction)
				providerCalled := false
				responseBytes := 0
				var questions []Question
				var suggestion *SourceMetadataSuggestion
				if organizeErr == nil {
					providerCalled = true
					callCtx, cancel := context.WithTimeout(workCtx, 2*time.Minute)
					response, callErr := provider.GenerateContent(callCtx, model, messages)
					callCtxErr := callCtx.Err()
					cancel()
					if ctx.Err() != nil {
						setFatalErr(ctx.Err())
						return
					}
					if stopFlag.Load() {
						return
					}
					if callErr != nil {
						if errors.Is(callErr, context.DeadlineExceeded) || errors.Is(callCtxErr, context.DeadlineExceeded) {
							organizeErr = newOrganizeFailureError(organizeCodeRequestTimeout, "request", "模型整理请求超时；原稿已保留，可只重试失败记录", true)
						} else {
							organizeErr = newOrganizeFailureError(organizeCodeRequestFailed, "request", "模型整理请求失败；原稿已保留，可只重试失败记录", true)
						}
					} else {
						responseBytes = len(response.Content)
						questions, suggestion, organizeErr = parseOrganizedResult(response.Content, record.ID, len(record.Images))
					}
				}
				failure, safeMessage := safeOrganizeFailure(organizeErr, model, providerCalled, responseBytes, attemptedAt)
				if storeErr := s.storeOrganizeResult(snapshot.ID, record.ID, questions, suggestion, failure, safeMessage); storeErr != nil {
					setFatalErr(storeErr)
					return
				}
				progressMu.Lock()
				if organizeErr != nil {
					progress.Failed++
				}
				progress.Done++
				notify(progress)
				progressMu.Unlock()
			}
		}()
	}

	for _, record := range targets {
		if stopFlag.Load() || workCtx.Err() != nil {
			break
		}
		select {
		case <-workCtx.Done():
			if ctx.Err() != nil {
				setFatalErr(ctx.Err())
			}
		case jobs <- record:
		}
		if stopFlag.Load() {
			break
		}
	}
	close(jobs)
	wg.Wait()

	if fatalErr != nil {
		return fatalErr
	}
	if err = ctx.Err(); err != nil {
		return err
	}
	return organizeBatchError(progress.Failed)
}

func (s *Store) storeOrganizeResult(sessionID, recordID string, questions []Question, suggestion *SourceMetadataSuggestion, failure *OrganizeFailure, safeMessage string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if err := s.ensureWriteAllowedLocked(); err != nil {
		return err
	}
	if s.current != nil && s.current.ID == sessionID {
		target := findRecord(s.current, recordID)
		if target == nil {
			return fmt.Errorf("原始记录已不存在")
		}
		applyDetailedOrganizeResult(target, questions, suggestion, failure, safeMessage)
		s.dirty = true
		if err := s.saveLocked(); err != nil {
			return fmt.Errorf("整理结果未能保存，请重试保存: %w", err)
		}
		return nil
	}

	session, base, err := s.readSession(sessionID)
	if err != nil {
		return err
	}
	target := findRecord(session, recordID)
	if target == nil {
		return fmt.Errorf("原始记录已不存在")
	}
	applyDetailedOrganizeResult(target, questions, suggestion, failure, safeMessage)
	if err = s.saveSessionLocked(session, base, nil); err != nil {
		return fmt.Errorf("整理结果未能保存，请重试保存: %w", err)
	}
	return nil
}

func applyOrganizeResult(target *Record, questions []Question, suggestion *SourceMetadataSuggestion, organizeErr error) {
	failure, message := safeOrganizeFailure(organizeErr, "", false, 0, time.Now().UTC())
	applyDetailedOrganizeResult(target, questions, suggestion, failure, message)
}

func applyDetailedOrganizeResult(target *Record, questions []Question, suggestion *SourceMetadataSuggestion, failure *OrganizeFailure, safeMessage string) {
	if failure != nil {
		target.OrganizeError = safeMessage
		target.OrganizeFailure = failure
		return
	}
	target.Questions = questions
	target.MetadataSuggestion = suggestion
	target.OrganizeError = ""
	target.OrganizeFailure = nil
}
