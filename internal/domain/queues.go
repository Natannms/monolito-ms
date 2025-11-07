package domain

// Nomes de filas para roteamento por tipo de arquivo.
const (
	QueueTextDocuments = "queue.text_documents" // .pdf, .docx, .txt
	QueueSpreadsheets  = "queue.spreadsheets"   // .csv, .xlsx
	QueueAudioConvert  = "queue.audio_conversion" // .opus, .m4a
	QueueAVReady       = "queue.av_ready"       // .mp3, .mp4
)