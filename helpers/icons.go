package helpers

import (
	"github.com/APTrust/registry/constants"
)

// IconMissing is the icon we show for items that are not in the IconMap.
// This appears as a question mark. If you see it on any web
// page, you should know to add an appropriate icon to the IconMap.
var IconMissing = `help_outline`

// IconMap maps strings to Material icons.
var IconMap = map[string]string{

	// Premis Event Icons.
	// Note that we use only 7 or so event types,
	// so we don't define an icon for every type.
	constants.EventStringAccessAssignment:     "admin_panel_settings",
	constants.EventStringCreation:             "add_circle_outline",
	constants.EventStringDeletion:             "delete_forever",
	constants.EventStringDigestCalculation:    "description",
	constants.EventStringFixityCheck:          "fingerprint",
	constants.EventStringIdentifierAssignment: "search",
	constants.EventStringIngestion:            "file_upload",
	constants.EventStringReplication:          "library_books",

	// WorkItem actions
	constants.ActionDelete:         "delete_forever",
	constants.ActionIngest:         "file_upload",
	constants.ActionRestoreFile:    "file_download",
	constants.ActionRestoreObject:  "file_download",
	constants.ActionGlacierRestore: "file_download",
	constants.ActionMove:           "file_export",
}

// IconMap maps events to Material icons.
var IconEventMap = map[int]string{

	// Premis Event Icons.
	// Note that we use only 7 or so event types,
	// so we don't define an icon for every type.
	constants.EventAccessAssignment:     "admin_panel_settings",
	constants.EventCreation:             "add_circle_outline",
	constants.EventDeletion:             "delete_forever",
	constants.EventDigestCalculation:    "description",
	constants.EventFixityCheck:          "fingerprint",
	constants.EventIdentifierAssignment: "search",
	constants.EventIngestion:            "file_upload",
	constants.EventReplication:          "library_books",
}

// BadgeClassMap maps work item status and other constant values
// to css badge classes.
var BadgeClassMap = map[string]string{
	constants.StatusCancelled: "is-cancelled",
	constants.StatusFailed:    "is-failed",
	constants.StatusPending:   "is-pending",
	constants.StatusStarted:   "is-started",
	constants.StatusSuccess:   "is-success",
	constants.StatusSuspended: "is-suspended",
}
