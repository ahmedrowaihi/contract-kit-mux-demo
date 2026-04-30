import Foundation

public struct TranslateCaptionsJobResponse: Codable {
    public let data: TranslateCaptionsJob

    public init(
        data: TranslateCaptionsJob
    ) {
        self.data = data
    }
}
