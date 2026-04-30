import Foundation

public enum AssetProgress_State: String, Codable {
    case ingesting = "ingesting"
    case transcoding = "transcoding"
    case completed = "completed"
    case live = "live"
    case errored = "errored"
}
