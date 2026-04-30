import Foundation

public struct GetLiveStreamPlaybackIDResponse: Codable {
    public let data: PlaybackID

    public init(
        data: PlaybackID
    ) {
        self.data = data
    }
}
