import Foundation

public enum DirectiveRunDetail_Status: String, Codable {
    case pending = "pending"
    case dispatching = "dispatching"
    case running = "running"
    case waiting = "waiting"
    case completed = "completed"
    case partial = "partial"
    case errored = "errored"
}
