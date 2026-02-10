package services

// TapiOutgoingCallResponse представляет ответ от TAPI на исходящий звонок
type TapiOutgoingCallResponse struct {
	Status            string                 `json:"status"`
	Details           string                 `json:"details"`
	AudioCoreResponse *TapiAudioCoreResponse `json:"audio_core_response"`
}

// TapiAudioCoreResponse представляет ответ от Audio Core
type TapiAudioCoreResponse struct {
	Duration     float64          `json:"duration"`
	ExportS3Path string           `json:"export_s3_path"`
	Dialog       []TapiDialogItem `json:"dialog"`
}

// TapiDialogItem представляет элемент диалога
type TapiDialogItem struct {
	Role string `json:"role"`
	Text string `json:"text"`
	Time string `json:"time"`
}
