import Foundation

public extension FindScenesAPI {
    /// POST /robots/v0/jobs/find-scenes
    func createFindScenesJob(
        body: CreateFindScenesJobRequest
    ) async throws -> FindScenesJobResponse {
        return try await self.createFindScenesJob(body: body, options: RequestOptions())
    }

    /// POST /robots/v0/jobs/find-scenes
    func createFindScenesJobWithResponse(
        body: CreateFindScenesJobRequest
    ) async throws -> (FindScenesJobResponse, HTTPURLResponse) {
        return try await self.createFindScenesJobWithResponse(body: body, options: RequestOptions())
    }

    /// GET /robots/v0/jobs/find-scenes/{JOB_ID}
    func getFindScenesJob(
        JOBID: String
    ) async throws -> FindScenesJobResponse {
        return try await self.getFindScenesJob(JOBID: JOBID, options: RequestOptions())
    }

    /// GET /robots/v0/jobs/find-scenes/{JOB_ID}
    func getFindScenesJobWithResponse(
        JOBID: String
    ) async throws -> (FindScenesJobResponse, HTTPURLResponse) {
        return try await self.getFindScenesJobWithResponse(JOBID: JOBID, options: RequestOptions())
    }
}
