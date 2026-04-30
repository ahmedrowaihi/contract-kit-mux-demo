import Foundation

public struct FindKeyMomentsJobOutputs: Codable {
    public let moments: [FindKeyMomentsJobOutputs_Moments]

    public init(
        moments: [FindKeyMomentsJobOutputs_Moments]
    ) {
        self.moments = moments
    }
}
