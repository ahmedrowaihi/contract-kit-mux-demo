import Foundation

public struct StatsCountsError: Codable {
    public let type: Any?
    public let messages: Any?

    public init(
        type: Any? = nil,
        messages: Any? = nil
    ) {
        self.type = type
        self.messages = messages
    }
}
