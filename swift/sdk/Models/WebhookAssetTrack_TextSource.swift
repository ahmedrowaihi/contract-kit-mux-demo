import Foundation

public enum WebhookAssetTrack_TextSource: String, Codable {
    case uploaded = "uploaded"
    case embedded = "embedded"
    case generatedLive = "generated_live"
    case generatedLiveFinal = "generated_live_final"
    case generatedVod = "generated_vod"
}
