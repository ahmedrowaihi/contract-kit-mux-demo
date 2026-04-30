import Foundation

public enum UpdateAssetMP4SupportRequest_Mp4Support: String, Codable {
    case standard = "standard"
    case none = "none"
    case capped1080p = "capped-1080p"
    case audioOnly = "audio-only"
    case audioOnlyCapped1080p = "audio-only,capped-1080p"
}
