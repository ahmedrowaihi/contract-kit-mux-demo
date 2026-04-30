import Foundation

public struct LiveStreamMetadata: Codable {
    public let title: String?

    public init(
        title: String? = nil
    ) {
        self.title = title
    }
}
