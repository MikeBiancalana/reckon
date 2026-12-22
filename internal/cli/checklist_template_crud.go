package cli

import (
	"fmt"
	"strings"
	"time"

	"github.com/MikeBiancalana/reckon/internal/checklist"
	"github.com/MikeBiancalana/reckon/internal/output"
	"github.com/spf13/cobra"
)

// checklistTemplateDetailsResult promotes the template model's fields flat
// into JSON. action is Pretty-only and therefore never appears in JSON.
type checklistTemplateDetailsResult struct {
	*checklist.Template
	action string
}

func (r checklistTemplateDetailsResult) Pretty() string {
	var b strings.Builder
	if r.action == "updated" {
		fmt.Fprintf(&b, "checklist: updated template %q (id %s)", r.Name, r.ID)
	} else {
		fmt.Fprintf(&b, "checklist: template %q (id %s)", r.Name, r.ID)
	}
	fmt.Fprintf(&b, "\n  created: %s", r.CreatedAt.Format(time.RFC3339))
	fmt.Fprintf(&b, "\n  updated: %s", r.UpdatedAt.Format(time.RFC3339))
	fmt.Fprintf(&b, "\n  items: %d", len(r.Items))
	for _, item := range r.Items {
		fmt.Fprintf(&b, "\n    %d. %s", item.Position, item.Text)
	}
	return b.String()
}

func runChecklistShowE(cmd *cobra.Command, args []string) error {
	defer resetChecklistFlags(cmd)

	mode, svc, db, err := setupChecklistRun()
	if err != nil {
		return fmt.Errorf("checklist show: %w", err)
	}
	defer db.Close()
	tpl, err := svc.GetTemplate(args[0])
	if err != nil {
		return fmt.Errorf("checklist show: %w", err)
	}
	// Show is a query: its data is the requested output, even with --quiet.
	if err := output.New(cmd.OutOrStdout(), mode).Print(checklistTemplateDetailsResult{Template: tpl}); err != nil {
		return fmt.Errorf("checklist show: print result: %w", err)
	}
	return nil
}

func runChecklistEditE(cmd *cobra.Command, args []string) error {
	defer resetChecklistFlags(cmd)

	flags := cmd.Flags()
	nameFlag, err := flags.GetString("name")
	if err != nil {
		return fmt.Errorf("checklist edit: read --name: %w", err)
	}
	itemFlag, err := flags.GetStringArray("item")
	if err != nil {
		return fmt.Errorf("checklist edit: read --item: %w", err)
	}
	itemsFileFlag, err := flags.GetString("items-file")
	if err != nil {
		return fmt.Errorf("checklist edit: read --items-file: %w", err)
	}
	rename := flags.Changed("name")
	replaceByFlag := flags.Changed("item")
	replaceByFile := flags.Changed("items-file")
	if !rename && !replaceByFlag && !replaceByFile {
		return fmt.Errorf("checklist edit: nothing to change (give --name, --item, or --items-file)")
	}
	if replaceByFlag && replaceByFile {
		return fmt.Errorf("checklist edit: --item and --items-file are mutually exclusive")
	}

	var newName *string
	if rename {
		name := strings.TrimSpace(nameFlag)
		if name == "" {
			return fmt.Errorf("checklist edit: --name must not be empty")
		}
		newName = &name
	}
	var items []string
	if replaceByFlag || replaceByFile {
		if replaceByFile {
			parsed, err := parseChecklistItemsFile(itemsFileFlag)
			if err != nil {
				return fmt.Errorf("checklist edit: %w", err)
			}
			items = parsed
		} else {
			items = append([]string{}, itemFlag...)
		}
		if len(items) == 0 {
			return fmt.Errorf("checklist edit: at least one item required")
		}
	}

	mode, svc, db, err := setupChecklistRun()
	if err != nil {
		return fmt.Errorf("checklist edit: %w", err)
	}
	defer db.Close()
	tpl, err := svc.UpdateTemplate(args[0], newName, items)
	if err != nil {
		return fmt.Errorf("checklist edit: %w", err)
	}
	if err := printChecklistResult(cmd, mode, checklistTemplateDetailsResult{Template: tpl, action: "updated"}); err != nil {
		return fmt.Errorf("checklist edit: print result: %w", err)
	}
	return nil
}

// checklistDeleteResult is the structured summary of one checklist delete.
type checklistDeleteResult struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

func (r checklistDeleteResult) Pretty() string {
	return fmt.Sprintf("checklist: deleted template %q (id %s)", r.Name, r.ID)
}

func runChecklistDeleteE(cmd *cobra.Command, args []string) error {
	defer resetChecklistFlags(cmd)

	mode, svc, db, err := setupChecklistRun()
	if err != nil {
		return fmt.Errorf("checklist delete: %w", err)
	}
	defer db.Close()
	tpl, err := svc.GetTemplate(args[0])
	if err != nil {
		return fmt.Errorf("checklist delete: %w", err)
	}
	if err := svc.DeleteTemplateByID(tpl.ID); err != nil {
		return fmt.Errorf("checklist delete: %w", err)
	}
	res := checklistDeleteResult{ID: tpl.ID, Name: tpl.Name}
	if err := printChecklistResult(cmd, mode, res); err != nil {
		return fmt.Errorf("checklist delete: print result: %w", err)
	}
	return nil
}
