import Foundation

public struct GetAssetOrLiveStreamIdResponse: Codable {
    public let data: GetAssetOrLiveStreamIdResponse_Data

    public init(
        data: GetAssetOrLiveStreamIdResponse_Data
    ) {
        self.data = data
    }
}
