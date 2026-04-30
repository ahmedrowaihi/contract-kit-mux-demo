import Foundation

public struct UpdateAssetMasterAccessRequest: Codable {
    public let masterAccess: UpdateAssetMasterAccessRequest_MasterAccess

    public init(
        masterAccess: UpdateAssetMasterAccessRequest_MasterAccess
    ) {
        self.masterAccess = masterAccess
    }

    enum CodingKeys: String, CodingKey {
        case masterAccess = "master_access"
    }
}
