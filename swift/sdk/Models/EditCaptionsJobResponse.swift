import Foundation

public struct EditCaptionsJobResponse: Codable {
    public let data: EditCaptionsJob

    public init(
        data: EditCaptionsJob
    ) {
        self.data = data
    }
}
