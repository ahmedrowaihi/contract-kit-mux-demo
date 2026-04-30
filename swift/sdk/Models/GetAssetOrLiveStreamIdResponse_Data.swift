import Foundation

public struct GetAssetOrLiveStreamIdResponse_Data: Codable {
    public let id: String
    public let policy: PlaybackPolicy
    public let object: GetAssetOrLiveStreamIdResponse_Data_Object

    public init(
        id: String,
        policy: PlaybackPolicy,
        object: GetAssetOrLiveStreamIdResponse_Data_Object
    ) {
        self.id = id
        self.policy = policy
        self.object = object
    }
}
