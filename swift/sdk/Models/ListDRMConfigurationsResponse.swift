import Foundation

public struct ListDRMConfigurationsResponse: Codable {
    public let data: [DRMConfiguration]

    public init(
        data: [DRMConfiguration]
    ) {
        self.data = data
    }
}
