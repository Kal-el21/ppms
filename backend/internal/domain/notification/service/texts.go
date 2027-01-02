package service

type text struct{ title, message string }

// texts memuat kalimat notifikasi per jenis dan bahasa. Isian %-nya diisi CreateNotificationParams.Args.
var texts = map[string]map[string]text{
	"REQUEST_SUBMITTED": {
		"id": {"Pengajuan project baru", `Pengajuan "%s" perlu Anda tinjau.`},
		"en": {"New project request", `The request "%s" needs your review.`},
	},
	"REQUEST_APPROVED": {
		"id": {"Pengajuan project disetujui", `Pengajuan Anda "%s" disetujui dan project-nya sudah dibuat.`},
		"en": {"Project request approved", `Your request "%s" has been approved and a project has been created.`},
	},
	"REQUEST_REJECTED": {
		"id": {"Pengajuan project ditolak", `Pengajuan Anda "%s" ditolak.`},
		"en": {"Project request rejected", `Your request "%s" has been rejected.`},
	},
	"REVISION_REQUESTED": {
		"id": {"Pengajuan project perlu direvisi", `Pengajuan Anda "%s" perlu direvisi.`},
		"en": {"Project request needs revision", `Your request "%s" needs revision.`},
	},
	"REQUEST_REVISED": {
		"id": {"Pengajuan project sudah direvisi", `Pengajuan "%s" sudah direvisi dan siap ditinjau.`},
		"en": {"Project request revised", `The request "%s" has been revised and is ready for review.`},
	},
	"TASK_ASSIGNED": {
		"id": {"Task baru untuk Anda", "Anda ditugaskan ke sebuah task baru."},
		"en": {"New task assigned", "You have been assigned to a new task."},
	},
	"TASK_COMPLETED": {
		"id": {"Task selesai", `Task "%s" sudah selesai.`},
		"en": {"Task completed", `The task "%s" has been completed.`},
	},
	"TASK_OVERDUE": {
		"id": {"Task terlambat", `Task "%s" sudah melewati tenggat.`},
		"en": {"Task overdue", `The task "%s" is overdue.`},
	},
	"TASK_DUE_SOON": {
		"id": {"Tenggat task sudah dekat", `Tenggat task "%s" adalah %s.`},
		"en": {"Task due soon", `The task "%s" is due on %s.`},
	},
	"BUDGET_WARNING": {
		"id": {"Peringatan budget", "Project sudah memakai %.1f%% budget, melewati batas 80%%."},
		"en": {"Budget warning", "The project has used %.1f%% of its budget, above the 80%% threshold."},
	},
	"BUDGET_OVER_LIMIT": {
		"id": {"Budget terlampaui", "Project sudah memakai %.1f%% dari budget yang dialokasikan."},
		"en": {"Budget exceeded", "The project has used %.1f%% of its allocated budget."},
	},
	"MILESTONE_COMPLETED": {
		"id": {"Milestone selesai", `Milestone "%s" sudah selesai.`},
		"en": {"Milestone completed", `The milestone "%s" has been completed.`},
	},
	"PROJECT_COMPLETED": {
		"id": {"Project selesai", "Project yang Anda ikuti sudah ditandai selesai."},
		"en": {"Project completed", "A project you are a member of has been marked as completed."},
	},
	"HANDOVER_CREATED": {
		"id": {"Handover baru untuk Anda", "Ada handover dokumen yang dikirim kepada Anda."},
		"en": {"New handover for you", "A document handover has been sent to you."},
	},
	"HANDOVER_CREATED_CONFIRM": {
		"id": {"Handover terkirim", "Handover Anda sudah dibuat dan dikirim."},
		"en": {"Handover sent", "Your handover has been created and sent."},
	},
	"HANDOVER_SENT": {
		"id": {"Handover baru untuk Anda", "Ada handover dokumen yang dikirim kepada Anda."},
		"en": {"New handover for you", "A document handover has been sent to you."},
	},
	"HANDOVER_RECEIVED": {
		"id": {"Handover diterima", "Handover yang Anda kirim sudah diterima."},
		"en": {"Handover received", "The handover you sent has been received."},
	},
}

var emailButton = map[string]string{"id": "Lihat Detail", "en": "View Details"}
