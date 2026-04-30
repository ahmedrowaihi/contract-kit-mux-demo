import Foundation

public struct SignalLiveStreamCompleteResponse: Codable {
    public let data: [String: Any]

    public init(
        data: [String: Any]
    ) {
        self.data = data
    }
}
