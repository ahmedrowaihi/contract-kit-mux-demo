import Foundation

public extension ModerateAPI {
    /// POST /robots/v0/jobs/moderate
    func createModerateJob(
        body: CreateModerateJobRequest
    ) async throws -> ModerateJobResponse {
        return try await self.createModerateJob(body: body, options: RequestOptions())
    }

    /// POST /robots/v0/jobs/moderate
    func createModerateJobWithResponse(
        body: CreateModerateJobRequest
    ) async throws -> (ModerateJobResponse, HTTPURLResponse) {
        return try await self.createModerateJobWithResponse(body: body, options: RequestOptions())
    }

    /// GET /robots/v0/jobs/moderate/{JOB_ID}
    func getModerateJob(
        JOBID: String
    ) async throws -> ModerateJobResponse {
        return try await self.getModerateJob(JOBID: JOBID, options: RequestOptions())
    }

    /// GET /robots/v0/jobs/moderate/{JOB_ID}
    func getModerateJobWithResponse(
        JOBID: String
    ) async throws -> (ModerateJobResponse, HTTPURLResponse) {
        return try await self.getModerateJobWithResponse(JOBID: JOBID, options: RequestOptions())
    }
}
