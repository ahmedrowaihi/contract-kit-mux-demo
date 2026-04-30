import Foundation

public enum WebhookAsset_Tracks_TextSource: String, Codable {
    case uploaded = "uploaded"
    case embedded = "embedded"
    case generatedLive = "generated_live"
    case generatedLiveFinal = "generated_live_final"
    case generatedVod = "generated_vod"
}
