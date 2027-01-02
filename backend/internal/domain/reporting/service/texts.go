package service

type text struct {
	projectReport, taskReport, budgetReport, milestoneReport, handoverReport string

	name, title, status, priority, progress, startDate, endDate, dueDate string
	allocated, used, remaining                                           string
	sender, receiver, deliveryDate, receivedAt                           string

	// values memuat label status dan prioritas.
	values map[string]string
}

var texts = map[string]text{
	"id": {
		projectReport: "Laporan Project", taskReport: "Laporan Task", budgetReport: "Laporan Budget",
		milestoneReport: "Laporan Milestone", handoverReport: "Laporan Handover",
		name: "Nama", title: "Judul", status: "Status", priority: "Prioritas", progress: "Progres (%)",
		startDate: "Mulai", endDate: "Selesai", dueDate: "Tenggat",
		allocated: "Dialokasikan", used: "Terpakai", remaining: "Sisa",
		sender: "Pengirim", receiver: "Penerima", deliveryDate: "Tanggal Kirim", receivedAt: "Diterima Pada",
		values: map[string]string{
			"PLANNED": "Direncanakan", "ACTIVE": "Aktif", "ON_HOLD": "Ditunda", "COMPLETED": "Selesai", "CANCELLED": "Dibatalkan",
			"TODO": "Belum Dikerjakan", "IN_PROGRESS": "Dikerjakan", "DONE": "Selesai",
			"LOW": "Rendah", "MEDIUM": "Sedang", "HIGH": "Tinggi", "URGENT": "Mendesak",
			"PENDING": "Menunggu", "RECEIVED": "Diterima", "RETURNED": "Dikembalikan",
		},
	},
	"en": {
		projectReport: "Project Report", taskReport: "Task Report", budgetReport: "Budget Report",
		milestoneReport: "Milestone Report", handoverReport: "Handover Report",
		name: "Name", title: "Title", status: "Status", priority: "Priority", progress: "Progress (%)",
		startDate: "Start Date", endDate: "End Date", dueDate: "Due Date",
		allocated: "Allocated", used: "Used", remaining: "Remaining",
		sender: "Sender", receiver: "Receiver", deliveryDate: "Delivery Date", receivedAt: "Received At",
		values: map[string]string{
			"PLANNED": "Planned", "ACTIVE": "Active", "ON_HOLD": "On Hold", "COMPLETED": "Completed", "CANCELLED": "Cancelled",
			"TODO": "To Do", "IN_PROGRESS": "In Progress", "DONE": "Done",
			"LOW": "Low", "MEDIUM": "Medium", "HIGH": "High", "URGENT": "Urgent",
			"PENDING": "Pending", "RECEIVED": "Received", "RETURNED": "Returned",
		},
	},
}

// value mengembalikan kode aslinya kalau labelnya belum ada, supaya isinya tidak pernah kosong.
func (t text) value(code string) string {
	if label, ok := t.values[code]; ok {
		return label
	}
	return code
}
