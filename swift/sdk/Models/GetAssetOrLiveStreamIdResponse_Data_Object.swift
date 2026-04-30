import Foundation

public struct GetAssetOrLiveStreamIdResponse_Data_Object: Codable {
    public let id: String
    public let type: GetAssetOrLiveStreamIdResponse_Data_Object_Type

    public init(
        id: String,
        type: GetAssetOrLiveStreamIdResponse_Data_Object_Type
    ) {
        self.id = id
        self.type = type
    }
}
