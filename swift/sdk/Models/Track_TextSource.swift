import Foundation

public enum Track_TextSource: String, Codable {
    case uploaded = "uploaded"
    case embedded = "embedded"
    case generatedLive = "generated_live"
    case generatedLiveFinal = "generated_live_final"
    case generatedVod = "generated_vod"
}
