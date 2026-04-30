import Foundation

public struct GetAssetPlaybackIDResponse: Codable {
    public let data: PlaybackID

    public init(
        data: PlaybackID
    ) {
        self.data = data
    }
}
