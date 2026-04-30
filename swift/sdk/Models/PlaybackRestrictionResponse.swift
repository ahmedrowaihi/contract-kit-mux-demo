import Foundation

public struct PlaybackRestrictionResponse: Codable {
    public let data: PlaybackRestriction

    public init(
        data: PlaybackRestriction
    ) {
        self.data = data
    }
}
