import Foundation

public struct LiveStreamResponse: Codable {
    public let data: LiveStream

    public init(
        data: LiveStream
    ) {
        self.data = data
    }
}
