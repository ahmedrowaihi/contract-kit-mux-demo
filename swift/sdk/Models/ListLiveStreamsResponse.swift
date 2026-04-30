import Foundation

public struct ListLiveStreamsResponse: Codable {
    public let data: [LiveStream]

    public init(
        data: [LiveStream]
    ) {
        self.data = data
    }
}
