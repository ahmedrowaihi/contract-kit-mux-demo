import Foundation

public struct ListPlaybackRestrictionsResponse: Codable {
    public let data: [PlaybackRestriction]

    public init(
        data: [PlaybackRestriction]
    ) {
        self.data = data
    }
}
