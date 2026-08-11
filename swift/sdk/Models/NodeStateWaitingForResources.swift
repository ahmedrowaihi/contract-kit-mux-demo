import Foundation

public struct NodeStateWaitingForResources: Codable {
    public let referenceId: String
    public let status: NodeStateWaitingForResources_Status
    public let workflowName: NodeStateWaitingForResources_WorkflowName

    public init(
        referenceId: String,
        status: NodeStateWaitingForResources_Status,
        workflowName: NodeStateWaitingForResources_WorkflowName
    ) {
        self.referenceId = referenceId
        self.status = status
        self.workflowName = workflowName
    }

    enum CodingKeys: String, CodingKey {
        case referenceId = "reference_id"
        case status
        case workflowName = "workflow_name"
    }
}
