import Foundation

public struct Resources: Codable {
    public let assets: [SlimlineAsset]

    public init(
        assets: [SlimlineAsset]
    ) {
        self.assets = assets
    }
}
