import Foundation

public struct CreatePlaybackIDResponse: Codable {
    public let data: PlaybackID

    public init(
        data: PlaybackID
    ) {
        self.data = data
    }
}
