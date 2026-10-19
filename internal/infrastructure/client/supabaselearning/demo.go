package supabaselearning

import "GList/internal/domain/platform"

func demo(action string) platform.ActionResult {
	switch action {
	case "profile":
		return platform.ActionResult{Summary: "Demo Supabase profile", Items: []platform.Item{{ID: "demo-user", Title: "learner@example.test", Subtitle: "demo user"}}}
	case listRecordsAction, createRecordAction:
		return platform.ActionResult{Summary: "Demo learning notes", Items: []platform.Item{{ID: "demo-note", Title: "Supabase learning note", Subtitle: "deterministic demo"}}}
	case "list_files":
		return platform.ActionResult{Summary: "Demo learning assets", Items: []platform.Item{{ID: "demo-file", Title: "welcome.txt", Subtitle: "deterministic demo"}}}
	case "upload_text":
		return platform.ActionResult{Summary: "Demo upload complete", Text: "demo upload: welcome.txt"}
	default:
		return platform.ActionResult{Summary: "Demo Supabase action"}
	}
}
