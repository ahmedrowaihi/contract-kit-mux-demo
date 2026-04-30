import Foundation

public struct DisableLiveStreamResponse: Codable {
    public let data: [String: Any]

    public init(
        data: [String: Any]
    ) {
        self.data = data
    }
}
