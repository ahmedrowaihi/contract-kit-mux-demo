import Foundation

public struct EnableLiveStreamResponse: Codable {
    public let data: [String: Any]

    public init(
        data: [String: Any]
    ) {
        self.data = data
    }
}
