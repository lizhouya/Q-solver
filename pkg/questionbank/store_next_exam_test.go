package questionbank

import (
	"errors"
	"strings"
	"testing"
)

func completedNextExamStore(t *testing.T) *Store {
	t.Helper()
	s := automaticBank(t)
	add(t, s, Completed)
	if _, dirty := s.Snapshot(); dirty {
		t.Fatal("测试前置分段不应为 dirty")
	}
	return s
}

func TestSealCurrentForNextSealsActiveAndNextBeginCreatesDifferentSession(t *testing.T) {
	s := completedNextExamStore(t)
	before, _ := s.Snapshot()

	result, err := s.SealCurrentForNext()
	if err != nil {
		t.Fatal(err)
	}
	if result.SessionID != before.ID || result.PreviousState != Active || result.SessionState != Ended || !result.Sealed {
		t.Fatalf("封存结果错误: %+v", result)
	}
	after, dirty := s.Snapshot()
	if dirty || after.ID != before.ID || after.State != Ended || after.EndedAt == nil {
		t.Fatalf("封存后的当前分段错误: session=%+v dirty=%v", after, dirty)
	}
	persisted := diskSession(t, s, before.ID)
	if persisted.State != Ended || persisted.EndedAt == nil {
		t.Fatalf("封存状态未原子落盘: %+v", persisted)
	}

	recordID, err := s.BeginWithContext([]string{shot(t, false)}, "next-model", "next-scene", true)
	if err != nil {
		t.Fatal(err)
	}
	next, _ := s.Snapshot()
	if recordID == "" || next.ID == before.ID || next.State != Active || len(next.Records) != 1 {
		t.Fatalf("下一次 BeginWithContext 未懒创建不同分段: before=%s next=%+v", before.ID, next)
	}
}

func TestSealCurrentForNextSealsPaused(t *testing.T) {
	s := completedNextExamStore(t)
	before, _ := s.Snapshot()
	reopened, err := NewStore(s.Root())
	if err != nil {
		t.Fatal(err)
	}
	if err = reopened.Open(before.ID); err != nil {
		t.Fatal(err)
	}
	paused, dirty := reopened.Snapshot()
	if dirty || paused.State != Paused {
		t.Fatalf("测试前置未得到已落盘 paused 分段: %+v dirty=%v", paused, dirty)
	}

	result, err := reopened.SealCurrentForNext()
	if err != nil {
		t.Fatal(err)
	}
	if result.PreviousState != Paused || result.SessionState != Ended || !result.Sealed {
		t.Fatalf("paused 封存结果错误: %+v", result)
	}
}

func TestSealCurrentForNextEndedAndExportedAreIdempotent(t *testing.T) {
	t.Run("ended", func(t *testing.T) {
		s := completedNextExamStore(t)
		id, err := s.SealCurrent()
		if err != nil {
			t.Fatal(err)
		}
		before, _ := s.Snapshot()
		result, err := s.SealCurrentForNext()
		if err != nil {
			t.Fatal(err)
		}
		after, dirty := s.Snapshot()
		if result.SessionID != id || result.PreviousState != Ended || result.SessionState != Ended || result.Sealed || dirty {
			t.Fatalf("ended 幂等结果错误: result=%+v session=%+v dirty=%v", result, after, dirty)
		}
		if after.EndedAt == nil || !after.EndedAt.Equal(*before.EndedAt) {
			t.Fatal("ended 幂等调用改写了 EndedAt")
		}
	})

	t.Run("exported", func(t *testing.T) {
		s := completedNextExamStore(t)
		id, err := s.SealCurrent()
		if err != nil {
			t.Fatal(err)
		}
		exported, err := s.ExportSession(id, ExportOptions{Name: "下一套前导出", RawOnly: true})
		if err != nil {
			t.Fatal(err)
		}
		before, _ := s.Snapshot()
		result, err := s.SealCurrentForNext()
		if err != nil {
			t.Fatal(err)
		}
		after, dirty := s.Snapshot()
		if result.PreviousState != Exported || result.SessionState != Exported || result.Sealed || dirty {
			t.Fatalf("exported 幂等结果错误: result=%+v session=%+v dirty=%v", result, after, dirty)
		}
		if after.ExportedAt == nil || before.ExportedAt == nil || !after.ExportedAt.Equal(*before.ExportedAt) || after.ExportDirectory != exported.Directory || len(after.Exports) != len(before.Exports) {
			t.Fatalf("exported 幂等调用破坏导出元数据: before=%+v after=%+v", before, after)
		}
	})
}

func TestSealCurrentForNextRejectsUnsafeStates(t *testing.T) {
	tests := []struct {
		name    string
		prepare func(*testing.T) *Store
		want    string
	}{
		{
			name: "nil current",
			prepare: func(t *testing.T) *Store {
				return automaticBank(t)
			},
			want: "暂无记录",
		},
		{
			name: "empty current",
			prepare: func(t *testing.T) *Store {
				s := automaticBank(t)
				if err := s.Start("单位", "综合"); err != nil {
					t.Fatal(err)
				}
				return s
			},
			want: "暂无记录",
		},
		{
			name: "discarded",
			prepare: func(t *testing.T) *Store {
				s := completedNextExamStore(t)
				if err := s.DiscardCurrent(); err != nil {
					t.Fatal(err)
				}
				return s
			},
			want: "已清空",
		},
		{
			name: "running",
			prepare: func(t *testing.T) *Store {
				s := automaticBank(t)
				if _, err := s.Begin([]string{shot(t, false)}, "model", "scene"); err != nil {
					t.Fatal(err)
				}
				return s
			},
			want: "正在处理",
		},
		{
			name: "dirty",
			prepare: func(t *testing.T) *Store {
				s := completedNextExamStore(t)
				s.dirty = true
				return s
			},
			want: "未落盘",
		},
		{
			name: "pending completion",
			prepare: func(t *testing.T) *Store {
				s := completedNextExamStore(t)
				current, _ := s.Snapshot()
				s.pendingCompletion = cloneSession(current)
				return s
			},
			want: "等待重试保存",
		},
		{
			name: "write blocked",
			prepare: func(t *testing.T) *Store {
				s := completedNextExamStore(t)
				s.writeBlocked = errors.New("synthetic write block")
				return s
			},
			want: "写入已阻止",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := tt.prepare(t)
			before, dirtyBefore := s.Snapshot()
			result, err := s.SealCurrentForNext()
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("未按预期拒绝: result=%+v err=%v", result, err)
			}
			after, dirtyAfter := s.Snapshot()
			if dirtyAfter != dirtyBefore {
				t.Fatalf("拒绝后 dirty 变化: before=%v after=%v", dirtyBefore, dirtyAfter)
			}
			if before == nil {
				if after != nil {
					t.Fatalf("拒绝后预建了分段: %+v", after)
				}
				return
			}
			if after == nil || after.ID != before.ID || after.State != before.State {
				t.Fatalf("拒绝后当前分段变化: before=%+v after=%+v", before, after)
			}
		})
	}
}

func TestSealCurrentForNextSaveFailureRestoresSessionAndDirty(t *testing.T) {
	s := completedNextExamStore(t)
	before, dirtyBefore := s.Snapshot()
	s.saveSessionHook = func(session *Session, _ string) error {
		if session.ID == before.ID && session.State == Ended {
			return errors.New("synthetic seal failure")
		}
		return nil
	}

	result, err := s.SealCurrentForNext()
	if err == nil || !strings.Contains(err.Error(), "synthetic seal failure") {
		t.Fatalf("保存失败未返回: result=%+v err=%v", result, err)
	}
	after, dirtyAfter := s.Snapshot()
	if dirtyAfter != dirtyBefore || after.ID != before.ID || after.State != Active || after.EndedAt != nil {
		t.Fatalf("保存失败后内存未恢复: before=%+v after=%+v dirtyBefore=%v dirtyAfter=%v", before, after, dirtyBefore, dirtyAfter)
	}
	persisted := diskSession(t, s, before.ID)
	if persisted.State != Active || persisted.EndedAt != nil {
		t.Fatalf("保存失败后磁盘状态变化: %+v", persisted)
	}
}

func TestPrepareNextSegmentWithMetaPersistsEmptySegmentAcrossRestart(t *testing.T) {
	// 1) 有记录的当前段会被封存，同时立即在磁盘生成已登记信息的空分段。
	s := completedNextExamStore(t)
	first, _ := s.Snapshot()
	sealRes, created, err := s.PrepareNextSegmentWithMeta(NextSegmentMeta{
		Name:    "字节后端一面",
		Company: "字节跳动",
		Type:    "算法与系统",
	})
	if err != nil {
		t.Fatalf("PrepareNextSegmentWithMeta failed: %v", err)
	}
	if !sealRes.Sealed || sealRes.SessionID != first.ID || created == nil || created.ID == first.ID {
		t.Fatalf("未正确封存旧段并创建新空段: seal=%+v created=%+v", sealRes, created)
	}
	if created.State != Active || len(created.Records) != 0 || created.Name != "字节后端一面" || !created.NameCustomized || created.Company != "字节跳动" || created.Type != "算法与系统" {
		t.Fatalf("新空分段元数据错误: %+v", created)
	}
	if diskSession(t, s, first.ID).State != Ended {
		t.Fatal("旧段未在磁盘封存为 Ended")
	}
	if diskCreated := diskSession(t, s, created.ID); diskCreated.Name != "字节后端一面" || diskCreated.State != Active || len(diskCreated.Records) != 0 {
		t.Fatalf("新空分段未落盘: %+v", diskCreated)
	}

	// 2) 在空分段上再次登记新信息时原地更新，不产生冗余空目录。
	_, updated, err := s.PrepareNextSegmentWithMeta(NextSegmentMeta{
		Name:    "腾讯前端二面",
		Company: "腾讯",
		Type:    "前端",
	})
	if err != nil {
		t.Fatalf("原地更新空分段失败: %v", err)
	}
	if updated == nil || updated.ID != created.ID || updated.Name != "腾讯前端二面" || updated.Company != "腾讯" || updated.Type != "前端" {
		t.Fatalf("空分段未原地更新: created=%s updated=%+v", created.ID, updated)
	}

	// 3) 模拟应用重启：重新 NewStore + List + Open，登记信息完整恢复且首题直接写入同一分段 ID。
	restarted, err := NewStore(s.Root())
	if err != nil {
		t.Fatal(err)
	}
	list, err := restarted.List()
	if err != nil || len(list) != 2 {
		t.Fatalf("重启后列表分段数异常: len=%d err=%v", len(list), err)
	}
	if list[0].ID != created.ID || list[0].Name != "腾讯前端二面" || list[0].Count != 0 || list[0].State != Active {
		t.Fatalf("重启后最新分段未保留空分段登记信息: %+v", list[0])
	}
	if err = restarted.Open(list[0].ID); err != nil {
		t.Fatalf("重启恢复空分段失败: %v", err)
	}
	recID, err := restarted.Begin([]string{shot(t, false)}, "model", "scene")
	if err != nil || recID == "" {
		t.Fatalf("重启后向已登记空分段首题写入失败: id=%q err=%v", recID, err)
	}
	afterWrite, _ := restarted.Snapshot()
	if afterWrite.ID != created.ID || afterWrite.Name != "腾讯前端二面" || afterWrite.Company != "腾讯" || len(afterWrite.Records) != 1 {
		t.Fatalf("首题未写入原登记空分段: %+v", afterWrite)
	}

	// 4) 从无当前分段的空 Store 直接登记下一套也能成功建空段，且支持 DeleteCurrent 物理清空。
	fresh, err := NewStore(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	_, freshCreated, err := fresh.PrepareNextSegmentWithMeta(NextSegmentMeta{Name: "美团算法", Company: "美团", Type: "笔试"})
	if err != nil || freshCreated == nil || freshCreated.Name != "美团算法" || len(freshCreated.Records) != 0 {
		t.Fatalf("空 Store 登记下一套失败: created=%+v err=%v", freshCreated, err)
	}
	deletedID, err := fresh.DeleteCurrent()
	if err != nil || deletedID != freshCreated.ID {
		t.Fatalf("清空误建空分段失败: id=%q err=%v", deletedID, err)
	}
}
