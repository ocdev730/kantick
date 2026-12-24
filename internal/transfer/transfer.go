// Package transfer exports selected active tasks to a portable ZIP archive and
// imports them back as new tasks.
//
// Export rules:
//   - only non-archived tasks selected by ID are exported;
//   - total_seconds is always written as 0 and time entries are never exported;
//   - descriptions keep their stored HTML (referencing /attachments/<hash>.<ext>)
//     and every referenced attachment is embedded under attachments/ in the ZIP.
//
// Import rules:
//   - no duplicate detection: every imported task is created as a new task;
//   - total_seconds starts at 0 and no time entries are created;
//   - attachments are validated (name/hash/MIME/size) and stored content-addressed
//     (already existing files are reused, never overwritten).
package transfer

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"task-todo/internal/apperr"
	"task-todo/internal/attachments"
	"task-todo/internal/models"
	"task-todo/internal/richtext"
	"task-todo/internal/service"
)

const (
	// Format identifies the archive type in manifest.json.
	Format = "kantick-tasks"
	// Version is the archive schema version.
	Version = 1

	manifestName = "manifest.json"
	tasksName    = "tasks.json"
	attachDir    = "attachments"

	// maxArchiveBytes caps the uncompressed archive size.
	maxArchiveBytes = 512 << 20 // 512 MiB
)

var (
	reAttachmentRef = regexp.MustCompile(`/attachments/([a-f0-9]{64}\.(?:png|jpg|gif|webp))`)
	reAttachment    = regexp.MustCompile(`^[a-f0-9]{64}\.(?:png|jpg|gif|webp)$`)
)

// Manifest describes an exported archive.
type Manifest struct {
	Format             string   `json:"format"`
	Version            int      `json:"version"`
	ExportedAt         string   `json:"exported_at"`
	TaskCount          int      `json:"task_count"`
	AttachmentCount    int      `json:"attachment_count"`
	MissingAttachments []string `json:"missing_attachments,omitempty"`
}

// ExportedTask is one task inside tasks.json. It intentionally has no IDs,
// column/category, archived flag, audit data, time entries or accumulated
// seconds: imported tasks always start unassigned in the backlog.
type ExportedTask struct {
	Title        string `json:"title"`
	Description  string `json:"description"`
	StartDate    string `json:"start_date"`
	EndDate      string `json:"end_date"`
	TotalSeconds int    `json:"total_seconds"`
}

// ExportResult summarizes an export.
type ExportResult struct {
	Tasks              int      `json:"tasks"`
	Attachments        int      `json:"attachments"`
	MissingAttachments []string `json:"missing_attachments,omitempty"`
}

// ImportOptions configures an import.
type ImportOptions struct {
	DryRun bool
}

// ImportSummary reports what an import did (or would do with DryRun).
type ImportSummary struct {
	TasksCreated       int      `json:"tasks_created"`
	AttachmentsCopied  int      `json:"attachments_copied"`
	AttachmentsSkipped int      `json:"attachments_skipped"`
	MissingAttachments []string `json:"missing_attachments,omitempty"`
	DryRun             bool     `json:"dry_run,omitempty"`
}

// Export builds a ZIP archive for the selected task IDs (which must be active).
func Export(svc *service.Service, ids []int64) ([]byte, ExportResult, error) {
	var result ExportResult
	if len(ids) == 0 {
		return nil, result, fmt.Errorf("no tasks selected")
	}
	tasks := make([]ExportedTask, 0, len(ids))
	attachmentNames := make([]string, 0)
	seenAttachments := map[string]bool{}
	seenIDs := map[int64]bool{}
	var missing []string
	seenMissing := map[string]bool{}

	for _, id := range ids {
		if seenIDs[id] {
			continue
		}
		seenIDs[id] = true
		task, gerr := svc.GetTask(id)
		if gerr != nil {
			return nil, result, gerr
		}
		if task.Archived {
			return nil, result, fmt.Errorf("task %d is archived; only active tasks can be exported", id)
		}
		et := ExportedTask{
			Title:        task.Title,
			Description:  task.Description,
			StartDate:    task.StartDate,
			EndDate:      task.EndDate,
			TotalSeconds: 0,
		}
		tasks = append(tasks, et)

		for _, m := range reAttachmentRef.FindAllStringSubmatch(task.Description, -1) {
			name := m[1]
			if seenAttachments[name] {
				continue
			}
			seenAttachments[name] = true
			attachmentNames = append(attachmentNames, name)
		}
	}

	// Read referenced attachment files; missing ones are reported, not fatal.
	attachDirPath, err := attachments.Dir()
	if err != nil {
		return nil, result, fmt.Errorf("attachments dir: %w", err)
	}
	attachData := make(map[string][]byte, len(attachmentNames))
	for _, name := range attachmentNames {
		data, rerr := os.ReadFile(filepath.Join(attachDirPath, name))
		if rerr != nil {
			if os.IsNotExist(rerr) {
				if !seenMissing[name] {
					seenMissing[name] = true
					missing = append(missing, name)
				}
				continue
			}
			return nil, result, fmt.Errorf("read attachment %s: %w", name, rerr)
		}
		attachData[name] = data
	}
	// Drop missing names from the attachment list/count.
	present := make([]string, 0, len(attachmentNames))
	for _, name := range attachmentNames {
		if _, ok := attachData[name]; ok {
			present = append(present, name)
		}
	}

	manifest := Manifest{
		Format:             Format,
		Version:            Version,
		ExportedAt:         time.Now().UTC().Format(time.RFC3339),
		TaskCount:          len(tasks),
		AttachmentCount:    len(present),
		MissingAttachments: missing,
	}
	manifestJSON, err := json.MarshalIndent(manifest, "", "  ")
	if err != nil {
		return nil, result, err
	}
	tasksJSON, err := json.MarshalIndent(tasks, "", "  ")
	if err != nil {
		return nil, result, err
	}

	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	writeFile := func(name string, data []byte) error {
		w, cerr := zw.Create(name)
		if cerr != nil {
			return cerr
		}
		_, werr := w.Write(data)
		return werr
	}
	if err := writeFile(manifestName, manifestJSON); err != nil {
		return nil, result, err
	}
	if err := writeFile(tasksName, tasksJSON); err != nil {
		return nil, result, err
	}
	for _, name := range present {
		if err := writeFile(attachDir+"/"+name, attachData[name]); err != nil {
			return nil, result, err
		}
	}
	if err := zw.Close(); err != nil {
		return nil, result, err
	}

	result = ExportResult{Tasks: len(tasks), Attachments: len(present), MissingAttachments: missing}
	return buf.Bytes(), result, nil
}

// Import creates new tasks from an exported ZIP archive. It never checks for
// duplicates: each call creates new tasks with new IDs.
func Import(svc *service.Service, zipData []byte, opts ImportOptions) (ImportSummary, error) {
	summary := ImportSummary{DryRun: opts.DryRun}
	if len(zipData) == 0 {
		return summary, fmt.Errorf("empty archive")
	}
	zr, err := zip.NewReader(bytes.NewReader(zipData), int64(len(zipData)))
	if err != nil {
		return summary, fmt.Errorf("invalid zip archive: %w", err)
	}

	var manifest Manifest
	var hasManifest bool
	var tasks []ExportedTask
	var hasTasks bool
	attachmentsData := map[string][]byte{}
	referencedAttachments := map[string]bool{}
	totalUncompressed := int64(0)

	for _, f := range zr.File {
		if f.FileInfo().IsDir() {
			continue
		}
		name := f.Name
		if totalUncompressed+int64(f.UncompressedSize64) > maxArchiveBytes {
			return summary, fmt.Errorf("archive exceeds the maximum uncompressed size")
		}
		rc, oerr := f.Open()
		if oerr != nil {
			return summary, fmt.Errorf("read %s: %w", name, oerr)
		}
		limited := io.LimitReader(rc, maxArchiveBytes+1)
		data, rerr := io.ReadAll(limited)
		_ = rc.Close()
		if rerr != nil {
			return summary, fmt.Errorf("read %s: %w", name, rerr)
		}
		totalUncompressed += int64(len(data))
		if totalUncompressed > maxArchiveBytes {
			return summary, fmt.Errorf("archive exceeds the maximum uncompressed size")
		}

		switch {
		case name == manifestName:
			if err := json.Unmarshal(data, &manifest); err != nil {
				return summary, fmt.Errorf("invalid manifest.json: %w", err)
			}
			hasManifest = true
		case name == tasksName:
			if err := json.Unmarshal(data, &tasks); err != nil {
				return summary, fmt.Errorf("invalid tasks.json: %w", err)
			}
			hasTasks = true
		case strings.HasPrefix(name, attachDir+"/"):
			base := strings.TrimPrefix(name, attachDir+"/")
			if !reAttachment.MatchString(base) {
				return summary, fmt.Errorf("invalid attachment entry %q", name)
			}
			if len(data) > attachments.MaxBytes {
				return summary, fmt.Errorf("attachment %s exceeds the maximum size", base)
			}
			sum := sha256.Sum256(data)
			hash := hex.EncodeToString(sum[:])
			if !strings.HasPrefix(base, hash+".") {
				return summary, fmt.Errorf("attachment %s does not match its content hash", base)
			}
			ext := "." + strings.TrimPrefix(base[64:], ".")
			mime := attachments.SniffMime(data)
			expectedExt := map[string]string{"image/png": ".png", "image/jpeg": ".jpg", "image/gif": ".gif", "image/webp": ".webp"}[mime]
			if expectedExt == "" {
				return summary, fmt.Errorf("attachment %s is not a supported image", base)
			}
			if ext != expectedExt {
				return summary, fmt.Errorf("attachment %s extension does not match its content type", base)
			}
			attachmentsData[base] = data
		default:
			return summary, fmt.Errorf("unexpected entry in archive: %q", name)
		}
	}
	if !hasManifest || !hasTasks {
		return summary, fmt.Errorf("archive is missing manifest.json or tasks.json")
	}
	if manifest.Format != Format {
		return summary, fmt.Errorf("unsupported archive format %q", manifest.Format)
	}
	if manifest.Version != Version {
		return summary, fmt.Errorf("unsupported archive version %d", manifest.Version)
	}
	if len(tasks) == 0 {
		return summary, fmt.Errorf("archive contains no tasks")
	}
	for _, t := range tasks {
		for _, m := range reAttachmentRef.FindAllStringSubmatch(t.Description, -1) {
			referencedAttachments[m[1]] = true
		}
	}
	for name := range referencedAttachments {
		if _, ok := attachmentsData[name]; !ok {
			summary.MissingAttachments = append(summary.MissingAttachments, name)
		}
	}

	// Preflight: validate every task before writing anything (attachments or
	// rows), so a failing import does not leave copied attachments behind.
	for i, et := range tasks {
		if strings.TrimSpace(et.Title) == "" {
			return summary, fmt.Errorf("task %d has an empty title", i+1)
		}
		if strings.TrimSpace(et.Description) != "" {
			if _, serr := richtext.SanitizeHTML(et.Description); serr != nil {
				return summary, fmt.Errorf("task %q has invalid description HTML: %v", et.Title, serr)
			}
		}
		for _, d := range []string{et.StartDate, et.EndDate} {
			if len(d) > 10 {
				d = d[:10]
			}
			if _, terr := time.Parse("2006-01-02", d); terr != nil {
				return summary, apperr.New(apperr.CodeDateInvalid, "invalid date %q (expected YYYY-MM-DD)", d)
			}
		}
	}

	// Attachments: validate/copy (or count in dry-run).
	attachDirPath, err := attachments.Dir()
	if err != nil {
		return summary, fmt.Errorf("attachments dir: %w", err)
	}
	for name, data := range attachmentsData {
		if !referencedAttachments[name] {
			continue // ignore unreferenced extra files
		}
		path := filepath.Join(attachDirPath, name)
		if _, statErr := os.Stat(path); statErr == nil {
			summary.AttachmentsSkipped++
			continue
		}
		if opts.DryRun {
			summary.AttachmentsCopied++
			continue
		}
		url, serr := attachments.Save(data)
		if serr != nil {
			return summary, fmt.Errorf("store attachment %s: %w", name, serr)
		}
		if url != attachments.URLPrefix+name {
			return summary, fmt.Errorf("attachment %s stored with unexpected name %s", name, url)
		}
		summary.AttachmentsCopied++
	}

	// Import tasks in order: every imported task starts unassigned in the
	// backlog with the default category. No duplicate detection is performed.
	for i, et := range tasks {
		title := strings.TrimSpace(et.Title)
		if title == "" {
			return summary, fmt.Errorf("task %d has an empty title", i+1)
		}
		desc := et.Description
		if strings.TrimSpace(desc) != "" {
			sanitized, serr := richtext.SanitizeHTML(desc)
			if serr != nil {
				return summary, fmt.Errorf("task %q has invalid description HTML: %v", title, serr)
			}
			desc = sanitized
		}
		if opts.DryRun {
			summary.TasksCreated++
			continue
		}
		task := models.Task{
			Title:        title,
			Description:  desc,
			ColumnID:     nil,
			CategoryID:   1,
			StartDate:    et.StartDate,
			EndDate:      et.EndDate,
			TotalSeconds: 0,
		}
		if _, cerr := svc.CreateTask(task); cerr != nil {
			return summary, fmt.Errorf("create task %q: %w", title, cerr)
		}
		summary.TasksCreated++
	}
	return summary, nil
}

// ParseIDList parses a comma-separated list of task IDs.
func ParseIDList(s string) ([]int64, error) {
	var ids []int64
	for _, part := range strings.Split(s, ",") {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		id, err := strconv.ParseInt(part, 10, 64)
		if err != nil || id <= 0 {
			return nil, fmt.Errorf("invalid task ID %q", part)
		}
		ids = append(ids, id)
	}
	if len(ids) == 0 {
		return nil, fmt.Errorf("no task IDs given")
	}
	return ids, nil
}
