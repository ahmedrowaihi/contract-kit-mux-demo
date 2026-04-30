import Foundation

public struct DRMConfigurationResponse: Codable {
    public let data: DRMConfiguration

    public init(
        data: DRMConfiguration
    ) {
        self.data = data
    }
}
