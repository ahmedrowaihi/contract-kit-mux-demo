import Foundation

public enum LiveStreamStatus: String, Codable {
    case active = "active"
    case idle = "idle"
    case disabled = "disabled"
}
