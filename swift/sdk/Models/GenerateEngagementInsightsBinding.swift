import Foundation

public struct GenerateEngagementInsightsBinding: Codable {
    public let referenceId: String
    public let workflow: GenerateEngagementInsightsBinding_Workflow
    public let inputs: [String]?
    public let params: GenerateEngagementInsightsBindingParameters?

    public init(
        referenceId: String,
        workflow: GenerateEngagementInsightsBinding_Workflow,
        inputs: [String]? = nil,
        params: GenerateEngagementInsightsBindingParameters? = nil
    ) {
        self.referenceId = referenceId
        self.workflow = workflow
        self.inputs = inputs
        self.params = params
    }

    enum CodingKeys: String, CodingKey {
        case referenceId = "reference_id"
        case workflow
        case inputs
        case params
    }
}
