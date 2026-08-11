import Foundation

public struct GeneratePremiumCaptionsJobResponse: Codable {
    public let data: GeneratePremiumCaptionsJob

    public init(
        data: GeneratePremiumCaptionsJob
    ) {
        self.data = data
    }
}
