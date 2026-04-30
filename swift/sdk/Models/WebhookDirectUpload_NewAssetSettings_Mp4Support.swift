import Foundation

public enum WebhookDirectUpload_NewAssetSettings_Mp4Support: String, Codable {
    case none = "none"
    case standard = "standard"
    case capped1080p = "capped-1080p"
    case audioOnly = "audio-only"
    case audioOnlyCapped1080p = "audio-only,capped-1080p"
}
